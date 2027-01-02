package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

const protocolVersion = "2024-11-05"

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

var toolDefinitions = []toolDefinition{
	{"search_components", "Find Gallery forms by code, copied form links, English or Chinese name, common use, group, package, topic, or public control.", objectSchema(
		map[string]any{
			"query": stringProperty("Catalog code, copied Gallery form link, text containing codes, name, or search phrase."),
			"group": stringProperty("Exact English or Chinese Gallery group name."),
			"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 50, "default": 15},
		}, "query")},
	{"get_component_guide", "Read the English component usage guide(s) for a Gallery form code, guide slug, or public Go package.", objectSchema(
		map[string]any{"target": stringProperty("Gallery form code, guide slug, or public package (ui/<pkg> or x/<pkg>, such as ui/button).")}, "target")},
	{"get_component_api", "Read the current package documentation and exported Go declarations, including methods and constants.", objectSchema(
		map[string]any{"pkg": stringProperty("Public package under ui/ or x/, for example ui/button or button.")}, "pkg")},
	{"get_component_example", "Read Gallery Go examples and source locations by form code or topic, or find examples using a public Go package.", objectSchema(
		map[string]any{"target": stringProperty("Gallery form code, topic, or public package (ui/<pkg> or x/<pkg>, such as ui/button).")}, "target")},
	{"list_theme_tokens", "Read the semantic token and appearance contracts and the built-in syntax styles in display order. Pass section (\"appearances\", \"syntax\", or \"tokens\") to fetch only what you need instead of the default \"all\" payload (~112 KiB).", objectSchema(
		map[string]any{"section": map[string]any{
			"type":        "string",
			"enum":        []string{"all", "tokens", "appearances", "syntax"},
			"default":     "all",
			"description": "Subset to return; prefer \"appearances\", \"syntax\", or \"tokens\" over \"all\" to keep responses compact.",
		}})},
}

func stringProperty(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func objectSchema(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

type server struct {
	version string
	source  fs.FS
	catalog catalogCache
}

func serve(in io.Reader, out io.Writer, source fs.FS, version string) error {
	s := server{source: source, version: version}
	reader := bufio.NewReaderSize(in, 1<<20)
	encoder := json.NewEncoder(out)
	encoder.SetEscapeHTML(false)
	for {
		line, err := reader.ReadSlice('\n')
		var reply *response
		if err == bufio.ErrBufferFull {
			// Drain the rest of this request without retaining it or guessing its ID.
			nonblank := len(bytes.TrimSpace(line)) > 0
			for err == bufio.ErrBufferFull {
				line, err = reader.ReadSlice('\n')
				nonblank = nonblank || len(bytes.TrimSpace(line)) > 0
			}
			if nonblank {
				reply = parseError()
			}
		} else if err == nil || err == io.EOF {
			reply = s.handleRequest(line)
		}
		if err != nil && err != io.EOF {
			return fmt.Errorf("read MCP request: %w", err)
		}
		if reply != nil {
			if err := encoder.Encode(reply); err != nil {
				return fmt.Errorf("write MCP response: %w", err)
			}
		}
		if err == io.EOF {
			return nil
		}
	}
}

func parseError() *response {
	return &response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32700, "Parse error"}}
}

func (s *server) handleRequest(line []byte) *response {
	line = bytes.TrimSpace(line)
	if len(line) == 0 {
		return nil
	}
	reply := &response{JSONRPC: "2.0", ID: json.RawMessage("null")}
	if !json.Valid(line) {
		return parseError()
	}
	var req request
	if line[0] != '{' || json.Unmarshal(line, &req) != nil ||
		req.JSONRPC != "2.0" || req.Method == "" || !validID(req.ID) {
		reply.Error = &rpcError{-32600, "Invalid request"}
		return reply
	}
	if len(req.ID) == 0 {
		// MCP notifications never receive a response.
		return nil
	}
	reply.ID = req.ID
	reply.Result, reply.Error = s.dispatch(req)
	return reply
}

func validID(id json.RawMessage) bool {
	if len(id) == 0 {
		return true
	}
	switch id[0] {
	case '"', '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return true
	}
	return false
}

func (s *server) dispatch(req request) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if err := decodeObject(req.Params, &params, ""); err != nil {
			return nil, invalidParams(err.Error())
		}
		// This server implements the 2024-11-05 contract. Return it when the
		// client's preferred version differs so the client can negotiate.
		return map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"instructions":    "These tools describe Mila UI " + s.version + ". Mention this version when explaining version-specific usage.",
			"serverInfo":      map[string]string{"name": "mila-ui-mcp", "version": s.version},
		}, nil
	case "ping", "tools/list":
		var params struct{}
		if err := decodeObject(req.Params, &params, ""); err != nil {
			return nil, invalidParams(err.Error())
		}
		if req.Method == "ping" {
			return map[string]any{}, nil
		}
		return map[string]any{"tools": toolDefinitions}, nil
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := decodeObject(req.Params, &params, ""); err != nil {
			return nil, invalidParams(err.Error())
		}
		return s.callTool(params.Name, params.Arguments)
	default:
		return nil, &rpcError{-32601, "Method not found: " + req.Method}
	}
}

func decodeObject(raw json.RawMessage, into any, tool string) error {
	if len(raw) == 0 {
		raw = json.RawMessage("{}")
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		return fmt.Errorf("expected a JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if tool != "" {
		var properties map[string]any
		for _, def := range toolDefinitions {
			if def.Name == tool {
				properties = def.InputSchema["properties"].(map[string]any)
				break
			}
		}
		decoder.DisallowUnknownFields()
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return err
		}
		for _, name := range sortedKeys(fields) {
			if _, ok := properties[name]; !ok {
				return fmt.Errorf("unknown field %q", name)
			}
			if bytes.Equal(fields[name], []byte("null")) {
				return fmt.Errorf("%s cannot be null", name)
			}
		}
	}
	if err := decoder.Decode(into); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return fmt.Errorf("unexpected trailing JSON token")
		}
		return err
	}
	return nil
}

func invalidParams(message string) *rpcError {
	return &rpcError{-32602, message}
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError"`
}

func (s *server) callTool(name string, raw json.RawMessage) (any, *rpcError) {
	var result any
	var err error
	switch name {
	case "search_components":
		args := searchArguments{Limit: 15}
		if err := decodeObject(raw, &args, name); err != nil {
			return nil, invalidParams(err.Error())
		}
		if strings.TrimSpace(args.Query) == "" || args.Limit < 1 || args.Limit > 50 {
			return nil, invalidParams("query must be non-empty and limit must be between 1 and 50")
		}
		var catalog *componentCatalog
		if catalog, err = s.catalog.read(s.source); err == nil {
			result = catalog.search(args)
		}
	case "get_component_guide":
		var args struct {
			Target string `json:"target"`
		}
		if err := decodeObject(raw, &args, name); err != nil {
			return nil, invalidParams(err.Error())
		}
		target := strings.TrimSpace(args.Target)
		if target == "" {
			return nil, invalidParams("target must be non-empty")
		}
		var catalog *componentCatalog
		if catalog, err = s.catalog.read(s.source); err == nil {
			result, err = catalog.guide(target)
		}
	case "get_component_api":
		var args struct {
			Pkg string `json:"pkg"`
		}
		if err := decodeObject(raw, &args, name); err != nil {
			return nil, invalidParams(err.Error())
		}
		candidates := packageCandidates(args.Pkg)
		if !isPublicPackagePath(candidates[0]) {
			return nil, invalidParams("pkg must name a public ui or x package")
		}
		err = fmt.Errorf("No public package %s", candidates[0])
		for _, pkg := range candidates {
			if s.source == nil || !isPublicPackagePath(pkg) {
				continue
			}
			path := pkg + "/doc.go"
			info, probeErr := fs.Stat(s.source, path)
			if errors.Is(probeErr, fs.ErrNotExist) {
				continue
			}
			if probeErr != nil {
				err = fmt.Errorf("inspect %s: %w", path, probeErr)
			} else if info.IsDir() {
				err = fmt.Errorf("%s is a directory", path)
			} else {
				result, err = readPackageAPI(s.source, pkg)
			}
			break
		}
	case "get_component_example":
		var args struct {
			Target string `json:"target"`
		}
		if err := decodeObject(raw, &args, name); err != nil {
			return nil, invalidParams(err.Error())
		}
		target := strings.TrimSpace(args.Target)
		if target == "" {
			return nil, invalidParams("target must be non-empty")
		}
		var catalog *componentCatalog
		if catalog, err = s.catalog.read(s.source); err == nil {
			result, err = catalog.example(target)
		}
	case "list_theme_tokens":
		args := struct {
			Section string `json:"section"`
		}{Section: "all"}
		if err := decodeObject(raw, &args, name); err != nil {
			return nil, invalidParams(err.Error())
		}
		if !hasName(args.Section, "all", "tokens", "appearances", "syntax") {
			return nil, invalidParams("section must be all, tokens, appearances, or syntax")
		}
		result, err = listThemeTokens(s.source, args.Section)
	default:
		return nil, invalidParams("Unknown tool: " + name)
	}
	if err != nil {
		return toolResult{[]toolContent{{"text", err.Error()}}, true}, nil
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, &rpcError{-32603, "Could not encode tool result"}
	}
	return toolResult{[]toolContent{{"text", string(encoded)}}, false}, nil
}

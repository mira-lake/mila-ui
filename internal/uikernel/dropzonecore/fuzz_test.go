package dropzonecore

import (
	"bytes"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func FuzzAcceptMatchingAndFileClassification(f *testing.F) {
	f.Add(".PDF, .png, image/*, application/pdf", "REPORT.PDF", "", int64(1024))
	f.Add(".tar.gz, .md, text/*", "notes.tar.gz", "", int64(0))
	f.Add(".png, */*", "../../secret.exe", "application/octet-stream", int64(-5))
	f.Add("image/*, .svg", ".png", "IMAGE/PNG; charset=binary", int64(10*1024*1024-1))
	f.Add(".a,.b,.c,.d,.e,.f,.g,.h,.i,.j,.a,IMAGE/*,image/*", "dir/../.hidden", "text/x-go; charset=utf-8", int64(math.MaxInt64))
	f.Add(" , . , invalid , ", "", "  ", int64(math.MinInt64))
	f.Add(".ı", "x.ı", "", int64(1))

	f.Fuzz(func(t *testing.T, accept, name, mimeType string, size int64) {
		// Independent O(N) oracle for accept parsing & matching.
		var oracleRules []string
		seen := make(map[string]bool)
		wildcard := false
		for part := range strings.SplitSeq(strings.ToLower(accept), ",") {
			tok := strings.TrimSpace(part)
			if tok == "*" || tok == "*/*" {
				wildcard = true
				oracleRules = nil
				break
			}
			if tok == "" || seen[tok] {
				continue
			}
			seen[tok] = true
			oracleRules = append(oracleRules, tok)
		}

		spec := ParseAccept(accept)
		var wantExts, wantMIMEs []string
		for _, r := range oracleRules {
			if ext, ok := strings.CutPrefix(r, "."); ok {
				if ext != "" {
					wantExts = append(wantExts, ext)
				}
			} else if strings.Contains(r, "/") {
				wantMIMEs = append(wantMIMEs, r)
			}
		}
		if !slices.Equal(spec.Extensions, wantExts) {
			t.Fatalf("ParseAccept(%q).Extensions = %q want %q", accept, spec.Extensions, wantExts)
		}
		if !slices.Equal(spec.MIMETypes, wantMIMEs) {
			t.Fatalf("ParseAccept(%q).MIMETypes = %q want %q", accept, spec.MIMETypes, wantMIMEs)
		}

		// Independent MatchesAccept oracle.
		wantMatch := true
		if !wildcard && len(oracleRules) > 0 {
			wantMatch = false
			lowName := strings.ToLower(strings.TrimSpace(name))
			media, _, _ := strings.Cut(mimeType, ";")
			resolvedMIME := strings.ToLower(strings.TrimSpace(media))
			if strings.TrimSpace(mimeType) == "" {
				resolvedMIME = InferMIMEType(lowName)
			}
			for _, r := range oracleRules {
				if strings.HasPrefix(r, ".") {
					if strings.HasSuffix(lowName, r) {
						wantMatch = true
						break
					}
				} else if prefix, ok := strings.CutSuffix(r, "/*"); ok {
					if strings.HasPrefix(resolvedMIME, prefix+"/") {
						wantMatch = true
						break
					}
				} else if resolvedMIME != "" && resolvedMIME == r {
					wantMatch = true
					break
				}
			}
		}

		gotMatch := MatchesAccept(accept, name, mimeType)
		if gotMatch != wantMatch {
			t.Fatalf("MatchesAccept(%q, %q, %q) = %v want %v", accept, name, mimeType, gotMatch, wantMatch)
		}
		// Uppercasing accept preserves matching whenever ToLower(ToUpper(accept))
		// equals ToLower(accept) (excluding Unicode case-roundtrip asymmetries like Turkish ı).
		upperAccept := strings.ToUpper(accept)
		if strings.ToLower(upperAccept) == strings.ToLower(accept) {
			if gotUpper := MatchesAccept(upperAccept, name, mimeType); gotUpper != gotMatch {
				t.Fatalf("MatchesAccept case sensitivity on accept %q: %v vs %v", accept, gotMatch, gotUpper)
			}
		}

		// Category, MIME inference, and DecodableBitmapExtension invariants.
		cat := ClassifyFile(name, mimeType)
		if cat > CategoryCode {
			t.Fatalf("ClassifyFile(%q, %q) returned invalid category %d", name, mimeType, cat)
		}
		if inferred := InferMIMEType(name); inferred != strings.ToLower(inferred) {
			t.Fatalf("InferMIMEType(%q) not lowercase: %q", name, inferred)
		}
		ext := fileExtension(name)
		mimeMedia, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(mimeType)), ";")
		mimeMedia = strings.TrimSpace(mimeMedia)
		wantDecodable := slices.Contains([]string{"png", "jpg", "jpeg", "gif", "webp", "bmp"}, ext) ||
			slices.Contains([]string{"image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp"}, mimeMedia)
		if gotDec := DecodableBitmapExtension(name, mimeType); gotDec != wantDecodable {
			t.Fatalf("DecodableBitmapExtension(%q, %q) = %v want %v", name, mimeType, gotDec, wantDecodable)
		}

		// FormatFileSize invariants.
		formatted := FormatFileSize(size)
		if size <= 0 {
			if formatted != "0 B" {
				t.Fatalf("FormatFileSize(%d) = %q want \"0 B\"", size, formatted)
			}
		} else if !strings.HasSuffix(formatted, " B") && !strings.HasSuffix(formatted, " KB") && !strings.HasSuffix(formatted, " MB") {
			t.Fatalf("FormatFileSize(%d) = %q has unexpected unit", size, formatted)
		}
	})
}

func FuzzBatchAdmitterAndPreparationBudget(f *testing.F) {
	f.Add(".txt,.png,image/*", uint8(3), false, int64(500), []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11})
	f.Add("", uint8(0), true, int64(0), []byte{1, 1, 1, 2, 2, 3, 4, 5})
	f.Add(".pdf", uint8(5), false, int64(100), []byte{10, 20, 30, 40, 50, 60})
	f.Add("", uint8(5), false, int64(100), []byte{65, 1, 0, 1, 66, 2, 1, 2})

	f.Fuzz(func(t *testing.T, accept string, rawMax uint8, singleFile bool, maxSize int64, data []byte) {
		maxFiles := int(rawMax % 10)
		policy := ValidationPolicy{
			Accept:     accept,
			SingleFile: singleFile,
			MaxFiles:   maxFiles,
			MaxSize:    maxSize,
		}
		existingN := 0
		if len(data) > 0 {
			existingN = int(int8(data[0])) % 8
		}
		effExisting := max(0, existingN)
		existing := make([]PathIdentity, effExisting)
		for i := range effExisting {
			existing[i] = PathIdentity{
				Path:    "/disk/f" + strconv.Itoa(i%4) + ".txt",
				Size:    int64((i%3 + 1) * 100),
				ModNano: int64(i % 2),
			}
		}

		admitter := NewBatchAdmitter(policy, existingN, func(i int) (PathIdentity, bool) {
			return existing[i], true
		})

		effMax := EffectiveMaxFiles(singleFile, maxFiles)
		wantRoom := effMax
		if !singleFile {
			wantRoom = max(0, effMax-effExisting)
		}
		if admitter.MaxFiles() != effMax || admitter.Room() != wantRoom {
			t.Fatalf("MaxFiles=%d/%d Room=%d/%d", admitter.MaxFiles(), effMax, admitter.Room(), wantRoom)
		}

		// Independent oracle for BatchAdmitter.
		seenDisk := make(map[PathIdentity]bool)
		if !singleFile {
			for _, id := range existing {
				if id.Path != "" {
					seenDisk[id] = true
				}
			}
		}
		admitted := 0
		wantRejected := 0
		wantFirstRej := ""
		wantOverflow := false

		names := []string{"", "a.txt", "b.PNG", "../c.pdf", ".hidden", "noext", "bad.exe"}
		paths := []string{"", "/disk/f0.txt", "/disk/f1.txt", "/disk/new.png", "../../escape.txt"}
		mimes := []string{"", "image/png", "text/plain; charset=utf-8", "APPLICATION/PDF", "application/octet-stream"}

		for i := 0; i+3 < len(data) && i < 120; i += 4 {
			b0, b1, b2, b3 := data[i], data[i+1], data[i+2], data[i+3]
			in := CandidateInput{
				Name:     names[int(b0)%len(names)],
				Path:     paths[int(b1)%len(paths)],
				MIMEType: mimes[int(b2)%len(mimes)],
				Size:     int64(int(b3%6)-1) * 100,
				ModNano:  int64(b3 & 1),
			}
			if b0&64 != 0 {
				in.DataLen = int64((b3%4)+1) * 50
				if b2&64 != 0 {
					in.Source = SourcePath
				}
			}
			if b0&128 != 0 {
				in.ReadError = "unreadable"
			}

			got, dec := admitter.Evaluate(in)

			// Cross-check against oracle.
			normName := normalizeCandidateName(in.Name, in.Path)
			normMIME := normalizeMIME(normName, in.MIMEType)
			if !MatchesAccept(accept, normName, normMIME) {
				wantRejected++
				if wantRejected == 1 {
					wantFirstRej = normName
				}
				if dec != AdmitRejectedType {
					t.Fatalf("step %d: got dec=%v want AdmitRejectedType", i, dec)
				}
				continue
			}
			effPath := in.Path
			effSize := in.Size
			wantSource := in.Source
			if in.DataLen > 0 {
				if in.Path != "" {
					effPath = ""
					wantSource = SourceMemory
				}
				effSize = in.DataLen
			}
			if wantSource == SourceInitial {
				if effPath != "" {
					wantSource = SourcePath
				} else {
					wantSource = SourceMemory
				}
			}
			effSize = max(0, effSize)
			key := PathIdentity{Path: effPath, Size: effSize, ModNano: in.ModNano}
			if seenDisk[key] {
				if dec != AdmitDuplicate {
					t.Fatalf("step %d: got dec=%v want AdmitDuplicate", i, dec)
				}
				continue
			}
			if admitted == wantRoom {
				wantOverflow = true
				if dec != AdmitOverflow {
					t.Fatalf("step %d: got dec=%v want AdmitOverflow", i, dec)
				}
				continue
			}
			if dec != AdmitOK {
				t.Fatalf("step %d: got dec=%v want AdmitOK", i, dec)
			}
			if effPath != "" {
				seenDisk[key] = true
			}
			admitted++
			if got.Size != effSize || got.Source != wantSource ||
				got.TooLarge != (maxSize > 0 && effSize > maxSize) || got.Unreadable != (in.ReadError != "") {
				t.Fatalf("step %d: admitted mismatch got=%+v wantSize=%d wantSource=%v", i, got, effSize, wantSource)
			}
		}

		if admitter.RejectedCount() != wantRejected || admitter.FirstRejectedName() != wantFirstRej || admitter.Overflow() != wantOverflow {
			t.Fatalf("summary mismatch: rej=%d/%d first=%q/%q ov=%v/%v",
				admitter.RejectedCount(), wantRejected, admitter.FirstRejectedName(), wantFirstRej, admitter.Overflow(), wantOverflow)
		}

		// PreparationBudget conservation oracle.
		capJobs := int(rawMax%6) + 1
		capBytes := int64(maxFiles+1) * 100
		budget := NewPreparationBudget(capJobs, capBytes)
		type activeLease struct {
			lease *PreparationLease
			bytes int64
		}
		var leases []activeLease
		usedBytes := int64(0)

		for i := 0; i+1 < len(data) && i < 100; i += 2 {
			op, arg := data[i], data[i+1]
			switch op % 4 {
			case 0: // Admit
				sz := int64(int(arg%12)-1) * 25
				l := budget.Admit(sz)
				wantOK := sz >= 0 && len(leases) < capJobs && sz <= capBytes-usedBytes
				if (l != nil) != wantOK {
					t.Fatalf("Admit(%d) ok=%v want %v (jobs=%d/%d bytes=%d/%d)", sz, l != nil, wantOK, len(leases), capJobs, usedBytes, capBytes)
				}
				if l != nil {
					leases = append(leases, activeLease{lease: l, bytes: sz})
					usedBytes += sz
				}
			case 1: // Reserve
				if len(leases) == 0 {
					continue
				}
				idx := int(arg) % len(leases)
				sz := int64(int((arg>>3)%8)-1) * 20
				ok := leases[idx].lease.Reserve(sz)
				wantOK := sz >= 0 && sz <= capBytes-usedBytes
				if ok != wantOK {
					t.Fatalf("Reserve(%d) ok=%v want %v (bytes=%d/%d)", sz, ok, wantOK, usedBytes, capBytes)
				}
				if ok {
					leases[idx].bytes += sz
					usedBytes += sz
				}
			case 2: // Release + idempotent second release
				if len(leases) == 0 {
					continue
				}
				idx := int(arg) % len(leases)
				al := leases[idx]
				al.lease.Release()
				al.lease.Release()
				if al.lease.Reserve(1) {
					t.Fatal("released lease allowed Reserve(1)")
				}
				usedBytes -= al.bytes
				leases = slices.Delete(leases, idx, idx+1)
			case 3: // Cancel channel check
				if len(leases) == 0 {
					continue
				}
				idx := int(arg) % len(leases)
				ch := make(chan struct{})
				leases[idx].lease.SetCancel(ch)
				if leases[idx].lease.Canceled() {
					t.Fatal("open cancel channel reported Canceled")
				}
				close(ch)
				if !leases[idx].lease.Canceled() {
					t.Fatal("closed cancel channel did not report Canceled")
				}
			}
		}
		for _, al := range leases {
			al.lease.Release()
		}
		// After releasing all leases, full budget must be reclaimable.
		full := budget.Admit(capBytes)
		if full == nil {
			t.Fatalf("budget leaked after releasing all leases (capBytes=%d)", capBytes)
		}
		full.Release()
	})
}

func FuzzStoreLifecycleStashUploadAndHistory(f *testing.F) {
	f.Add([]byte{0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11})
	f.Add([]byte{0, 6, 0, 6, 0, 6, 1, 0, 2, 80, 2, 255, 4, 3, 10, 1, 10, 2})
	f.Add([]byte{7, 3, 8, 2, 9, 1, 10, 4, 12, 0, 0, 1, 3, 1})

	f.Fuzz(func(t *testing.T, ops []byte) {
		var s Store
		var stashes []uint64
		var tokens []AttemptToken
		var finishes []func()
		var history []HistoryItem

		checkInvariants := func(step int) {
			t.Helper()
			items := s.LiveItems()
			if len(items) != s.Len() {
				t.Fatalf("step %d: len(LiveItems)=%d != Len()=%d", step, len(items), s.Len())
			}
			seenIDs := make(map[string]bool, len(items))
			for i, it := range items {
				if it.ID == "" {
					t.Fatalf("step %d: empty ID at index %d", step, i)
				}
				if seenIDs[it.ID] {
					t.Fatalf("step %d: duplicate live ID %q", step, it.ID)
				}
				seenIDs[it.ID] = true
				if !s.HasItem(it.ID) {
					t.Fatalf("step %d: HasItem(%q) returned false for live item", step, it.ID)
				}
				if gotIdx := s.indexOf(it.ID); gotIdx != i {
					t.Fatalf("step %d: indexOf(%q)=%d want %d", step, it.ID, gotIdx, i)
				}
				if len(it.Data) > 0 {
					cloned, ok := s.ItemData(it.ID)
					if !ok || !bytes.Equal(cloned, it.Data) {
						t.Fatalf("step %d: ItemData(%q) mismatch", step, it.ID)
					}
					cloned[0] ^= 0xff
					if bytes.Equal(cloned, s.LiveItems()[i].Data) {
						t.Fatalf("step %d: ItemData aliased live entry Data", step)
					}
				}
			}
		}

		for i := 0; i+1 < len(ops) && i < 160; i += 2 {
			op, arg := ops[i], ops[i+1]
			switch op % 13 {
			case 0: // CommitAdded (multi or single; supports >=9 items to build s.positions)
				single := arg&1 != 0
				count := int((arg>>1)%5) + 1
				if single {
					count = 1
				}
				batch := make([]Entry, count)
				for j := range count {
					id := s.AllocateID()
					payload := []byte{byte(i), byte(j), arg}
					e := Entry{
						ID:       id,
						Name:     "file-" + id + ".txt",
						Size:     int64(len(payload)),
						Data:     payload,
						Progress: float32(arg),
					}
					e.NormalizeRestored()
					if e.Progress < 0 || e.Progress > 100 || e.Fresh {
						t.Fatalf("NormalizeRestored invalid: %+v", e)
					}
					batch[j] = e
				}
				oldCancels, _ := s.CommitAdded(batch, single, nil)
				CancelUploads(oldCancels)
			case 1: // StartUpload + SetAttemptCancel
				if s.Len() == 0 {
					continue
				}
				id := s.LiveItems()[int(arg)%s.Len()].ID
				snap, tok, ok := s.StartUpload(s.Epoch(), id)
				if s.Closed() {
					if ok {
						t.Fatal("StartUpload succeeded after Close")
					}
					continue
				}
				if !ok || snap.ID != id {
					t.Fatalf("StartUpload(%q) failed: ok=%v snap=%+v", id, ok, snap)
				}
				if len(snap.Data) > 0 {
					snap.Data[0] ^= 0x55
					liveData, _ := s.ItemData(id)
					if bytes.Equal(snap.Data, liveData) {
						t.Fatal("StartUpload snapshot aliased live Data")
					}
				}
				if !s.SetAttemptCancel(tok, func() {}) {
					t.Fatal("SetAttemptCancel failed for fresh active token")
				}
				tokens = append(tokens, tok)
			case 2: // SetAttemptProgress (monotonic + exact NaN / active receipt verification)
				if len(tokens) == 0 {
					continue
				}
				tok := tokens[int(arg)%len(tokens)]
				p := float32(int(arg%140) - 20)
				isNaN := arg == 255
				if isNaN {
					p = float32(math.NaN())
				}
				itBefore, _, liveBefore := s.activeTarget(tok)
				wasActive := itBefore != nil
				var before float32
				if wasActive {
					before = itBefore.Progress
				}
				changed, ok := s.SetAttemptProgress(tok, p)
				if ok != wasActive {
					t.Fatalf("SetAttemptProgress ok=%v want %v", ok, wasActive)
				}
				if !wasActive {
					if changed {
						t.Fatal("inactive token reported changed=true")
					}
					continue
				}
				itAfter, _, _ := s.activeTarget(tok)
				if isNaN {
					if changed || itAfter.Progress != before || math.IsNaN(float64(itAfter.Progress)) {
						t.Fatalf("NaN progress altered state: changed=%v %v -> %v", changed, before, itAfter.Progress)
					}
					continue
				}
				clamped := p
				if clamped < 0 {
					clamped = 0
				} else if clamped > 100 {
					clamped = 100
				}
				wantProg := before
				wantChanged := false
				if clamped > before {
					wantProg = clamped
					wantChanged = liveBefore
				}
				if itAfter.Progress != wantProg || changed != wantChanged {
					t.Fatalf("SetAttemptProgress(%v) from %v (live=%v): got (%v, changed=%v) want (%v, changed=%v)",
						p, before, liveBefore, itAfter.Progress, changed, wantProg, wantChanged)
				}
			case 3: // CompleteAttempt or FailAttempt
				if len(tokens) == 0 {
					continue
				}
				tok := tokens[int(arg)%len(tokens)]
				if arg&1 == 0 {
					_, _, ok := s.CompleteAttempt(tok)
					if ok && s.AttemptActive(tok) {
						t.Fatal("completed attempt still active")
					}
				} else {
					_, _, _, ok := s.FailAttempt(tok, "", "default", arg&2 != 0)
					if ok && s.AttemptActive(tok) {
						t.Fatal("failed attempt still active")
					}
				}
			case 4: // Remove live item
				if s.Len() == 0 {
					continue
				}
				id := s.LiveItems()[int(arg)%s.Len()].ID
				if hist, ok := s.HistoryItem(id); ok {
					if len(hist.Entry.Data) > 0 {
						snap := bytes.Clone(hist.Entry.Data)
						hist.Entry.Data[0] ^= 0xff
						if liveData, ok := s.ItemData(id); ok && bytes.Equal(hist.Entry.Data, liveData) {
							t.Fatalf("HistoryItem(%q) aliased live entry Data", id)
						}
						hist.Entry.Data = snap
					}
					history = append(history, hist)
				}
				_, cancel, ok := s.Remove(id)
				if !s.Closed() && !ok {
					t.Fatalf("Remove(%q) failed on live item", id)
				}
				if cancel != nil {
					cancel()
				}
				_, _, _ = s.TakePendingFocus()
			case 5: // Stash
				sid, ok := s.Stash(int(arg), arg&1 != 0)
				if ok {
					stashes = append(stashes, sid)
					if !s.HasStash(sid) {
						t.Fatalf("HasStash(%d) false right after Stash", sid)
					}
				}
			case 6: // Restore stash
				if len(stashes) == 0 {
					continue
				}
				idx := int(arg) % len(stashes)
				sid := stashes[idx]
				oldCancels, _, ok := s.Restore(sid)
				CancelUploads(oldCancels)
				if ok {
					stashes = slices.Delete(stashes, idx, idx+1)
					if s.HasStash(sid) {
						t.Fatalf("HasStash(%d) still true after Restore", sid)
					}
				}
			case 7: // Discard stash
				if len(stashes) == 0 {
					continue
				}
				idx := int(arg) % len(stashes)
				sid := stashes[idx]
				cancels, _, ok := s.Discard(sid)
				CancelUploads(cancels)
				if ok {
					stashes = slices.Delete(stashes, idx, idx+1)
				}
			case 8: // BeginReplace + ReserveReplaceIDs + ClaimReplaceID
				if s.Closed() {
					continue
				}
				oldCancels, finish := s.BeginReplace()
				CancelUploads(oldCancels)
				finishes = append(finishes, finish)
				gen := s.ResetLiveForReplace()
				rawCount := int(arg%5) + 1
				rawIDs := make([]string, rawCount)
				for j := range rawCount {
					switch (int(arg) + j) % 4 {
					case 0:
						rawIDs[j] = ""
					case 1:
						rawIDs[j] = "dup"
					case 2:
						rawIDs[j] = "dz-" + strconv.Itoa(int(arg)+j)
					default:
						rawIDs[j] = "custom-" + strconv.Itoa(j)
					}
				}
				plan := s.ReserveReplaceIDs(len(rawIDs), gen, func(k int) string { return rawIDs[k] })
				for _, raw := range rawIDs {
					id := s.ClaimReplaceID(plan, raw)
					s.AppendLive(Entry{ID: id, Name: id + ".txt"})
				}
			case 9: // Out-of-order finish retiring batch
				if len(finishes) == 0 {
					continue
				}
				idx := int(arg) % len(finishes)
				fn := finishes[idx]
				fn()
				fn() // idempotent
				finishes = slices.Delete(finishes, idx, idx+1)
			case 10: // HistoryItem re-insert: verify len, index placement, itemsGen, and positions rebuild
				if len(history) == 0 {
					continue
				}
				idx := int(arg) % len(history)
				h := history[idx]
				history = slices.Delete(history, idx, idx+1)
				if !s.HasItem(h.Entry.ID) {
					switch arg % 3 {
					case 1:
						h.Index = len(s.LiveItems()) + 10
					case 2:
						h.Index = -int(arg%5) - 1
					}
					// Force s.positions index build when len >= 9 before re-insert.
					if s.Len() >= 9 {
						_ = s.HasItem(s.LiveItems()[0].ID)
					}
					prevLen := s.Len()
					prevGen := s.Gen()
					wantPos := min(max(h.Index, 0), prevLen)
					s.InsertHistoryItem(h)
					if s.Closed() {
						if s.Len() != prevLen || s.Gen() != prevGen {
							t.Fatal("InsertHistoryItem mutated closed store")
						}
					} else {
						if s.Len() != prevLen+1 || s.Gen() != prevGen+1 {
							t.Fatalf("InsertHistoryItem len=%d/%d gen=%d/%d", s.Len(), prevLen+1, s.Gen(), prevGen+1)
						}
						if s.LiveItems()[wantPos].ID != h.Entry.ID {
							t.Fatalf("InsertHistoryItem placed %q at wrong index (want %d)", h.Entry.ID, wantPos)
						}
					}
				}
			case 11: // Error & Announcement & SetItemError
				s.SetError("err-" + strconv.Itoa(int(arg)))
				s.TranslateError("tr-" + strconv.Itoa(int(arg)))
				if arg&1 != 0 {
					s.ClearError()
				}
				s.SetAnnouncement("ann-" + strconv.Itoa(int(arg)))
				if s.Len() > 0 {
					id := s.LiveItems()[int(arg)%s.Len()].ID
					_ = s.SetItemError(id, "reason", "default")
				}
			case 12: // Close store on rare byte
				if arg == 0 {
					s.MarkClosed()
					s.ClearItems()
					CancelUploads(s.DetachUploads())
					s.DiscardAllStashed(func(_ any, cancels map[string]func()) {
						CancelUploads(cancels)
					})
					stashes = nil
				}
			}
			checkInvariants(i)
		}
		for _, fn := range finishes {
			fn()
		}
	})
}

func TestNewBatchAdmitterNegativeExistingCountClampsRoom(t *testing.T) {
	admitter := NewBatchAdmitter(ValidationPolicy{MaxFiles: 3}, -5, nil)
	if admitter.Room() != 3 || admitter.MaxFiles() != 3 {
		t.Fatalf("Room()=%d MaxFiles()=%d, want 3, 3", admitter.Room(), admitter.MaxFiles())
	}
	overflow := NewBatchAdmitter(ValidationPolicy{MaxFiles: 3}, math.MinInt, nil)
	if overflow.Room() != 3 {
		t.Fatalf("MinInt existingCount Room()=%d, want 3", overflow.Room())
	}
}

func TestInsertHistoryItemGuardsAndDataIsolation(t *testing.T) {
	var nilStore *Store
	nilStore.InsertHistoryItem(HistoryItem{Entry: Entry{ID: "x"}, Index: -1})

	var s Store
	for i := range 9 {
		s.AppendLive(Entry{ID: "k" + strconv.Itoa(i), Name: "k.txt", Data: []byte("data")})
	}
	// Trigger positions map creation for >8 items.
	if !s.HasItem("k0") || s.positions == nil {
		t.Fatal("expected positions index to be built for 9 items")
	}
	hist, ok := s.HistoryItem("k0")
	if !ok {
		t.Fatal("HistoryItem(k0) failed")
	}
	hist.Entry.Data[0] = 'X'
	if live, _ := s.ItemData("k0"); string(live) != "data" {
		t.Fatalf("HistoryItem aliased live Data: got %q", live)
	}

	s.Remove("k0")
	// Rebuild positions map again across remaining 8+1 items after adding one more.
	s.AppendLive(Entry{ID: "k9", Name: "k9.txt"})
	if !s.HasItem("k9") || s.positions == nil {
		t.Fatal("expected positions index to be built before InsertHistoryItem")
	}
	hist.Entry.Data = []byte("beta")
	hist.Index = -3
	prevGen := s.Gen()
	s.InsertHistoryItem(hist)
	if s.Len() != 10 || s.Gen() != prevGen+1 || s.LiveItems()[0].ID != "k0" || s.indexOf("k9") != 9 {
		t.Fatalf("InsertHistoryItem with built index failed: len=%d gen=%d first=%q idx9=%d",
			s.Len(), s.Gen(), s.LiveItems()[0].ID, s.indexOf("k9"))
	}
	hist.Entry.Data[0] = 'Z'
	if live, _ := s.ItemData("k0"); string(live) != "beta" {
		t.Fatalf("InsertHistoryItem aliased caller HistoryItem Data: got %q", live)
	}

	s.MarkClosed()
	s.InsertHistoryItem(HistoryItem{Entry: Entry{ID: "b"}, Index: 0})
	if s.HasItem("b") {
		t.Fatal("InsertHistoryItem mutated closed store")
	}
}

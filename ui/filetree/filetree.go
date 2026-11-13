package filetree

import (
	"github.com/egoist/mygo/ui"
	filetreecore "github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
)

// FileNode aliases the public filetree type.
type FileNode = filetreecore.FileNode

// FileTreeRead aliases the public filetree type.
type FileTreeRead = filetreecore.FileTreeRead

// FileSubscription aliases the public filetree type.
type FileSubscription = filetreecore.FileSubscription

// FileTreeState aliases the public filetree type.
type FileTreeState = filetreecore.FileTreeState

// FileTreeDensity aliases the public filetree type.
type FileTreeDensity = filetreecore.FileTreeDensity

// FileTreeDensityCompact is a filetree constant.
const FileTreeDensityCompact = filetreecore.FileTreeDensityCompact

// FileTreeDensityComfortable is a filetree constant.
const FileTreeDensityComfortable = filetreecore.FileTreeDensityComfortable

// FileTreeSort aliases the public filetree type.
type FileTreeSort = filetreecore.FileTreeSort

// FileTreeSortHost is a filetree constant.
const FileTreeSortHost = filetreecore.FileTreeSortHost

// FileTreeSortName is a filetree constant.
const FileTreeSortName = filetreecore.FileTreeSortName

// FileTreeItem aliases the public filetree type.
type FileTreeItem = filetreecore.FileTreeItem

// FileTreeStatusTone aliases the public filetree type.
type FileTreeStatusTone = filetreecore.FileTreeStatusTone

// FileTreeStatusNormal is a filetree constant.
const FileTreeStatusNormal = filetreecore.FileTreeStatusNormal

// FileTreeStatusSuccess is a filetree constant.
const FileTreeStatusSuccess = filetreecore.FileTreeStatusSuccess

// FileTreeStatusWarning is a filetree constant.
const FileTreeStatusWarning = filetreecore.FileTreeStatusWarning

// FileTreeStatusDanger is a filetree constant.
const FileTreeStatusDanger = filetreecore.FileTreeStatusDanger

// FileTreeAction aliases the public filetree type.
type FileTreeAction = filetreecore.FileTreeAction

// FileTreeNewFile is a filetree constant.
const FileTreeNewFile = filetreecore.FileTreeNewFile

// FileTreeNewDirectory is a filetree constant.
const FileTreeNewDirectory = filetreecore.FileTreeNewDirectory

// FileTreeRename is a filetree constant.
const FileTreeRename = filetreecore.FileTreeRename

// FileTreeDelete is a filetree constant.
const FileTreeDelete = filetreecore.FileTreeDelete

// FileTreeMove is a filetree constant.
const FileTreeMove = filetreecore.FileTreeMove

// FileTreeActionRequest aliases the public filetree type.
type FileTreeActionRequest = filetreecore.FileTreeActionRequest

// FileTreeOptions aliases the public filetree type.
type FileTreeOptions = filetreecore.FileTreeOptions

// FileTree delegates to the filetree component implementation.
func FileTree(c *ui.Context, s *FileTreeState, o FileTreeOptions) ui.Element {
	return filetreecore.FileTree(c, s, o)
}

// FileRef aliases the public filetree type.
type FileRef = filetreecore.FileRef

// RetainFileNodes preserves expanded directory state across refreshed node slices.
func RetainFileNodes(old, next []*FileNode) { filetreecore.FileRetainNodes(old, next) }

// NaturalCompareFiles compares two file names using human numeric order.
func NaturalCompareFiles(a, b string) int { return filetreecore.FileTreeNaturalCompare(a, b) }

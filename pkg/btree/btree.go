package btree

import "github.com/chyiyaqing/gdb/pkg/utils"

/*
# A node
| type | nkeys |  pointers  |   offsets  | key-values | unused |
|  2B  |   2B  | nkeys * 8B | nkeys * 2B |     ...    |        |

# A KV
| klen | vlen | key | val |
|  2B  |  2B  | ... | ... |
*/

const (
	HEADER = 4

	BTREE_PAGE_SIZE    = 4096 //
	BTREE_MAX_KEY_SIZE = 1000
	BTREE_MAX_VAL_SIZE = 3000
)

type BNode []byte // can be dumped to the disk

type BTree struct {
	// pointer (a nonzero page number)
	root uint64

	// callbacks for managing on-disk pages
	get func(uint64) []byte // dereference a pointer, reads a page from disk
	new func([]byte) uint64 // allocate a new page, allocates and writes a new page
	del func(uint64)        // deallocate a page
}

const (
	BNODE_NODE = 1 // internal nodes without values
	BNODE_LEAF = 2 // leaf nodes with values
)

func init() {
	node1max := HEADER + 8 + 2 + 4 + BTREE_MAX_KEY_SIZE + BTREE_MAX_VAL_SIZE
	utils.Assert(node1max <= BTREE_PAGE_SIZE, "Exceeded page size!")
}

# B+Tree Node and Insertion

## 节点格式

* 1. 固定大小的标头: 包含节点类型(叶节点或内部节点),键数量
* 2. 指向内部节点的子节点的指针列表
* 3. KV的偏移量列表

| type | nkeys |  pointers  |   offsets  | key-values | unused |
|  2B  |   2B  | nkeys * 8B | nkeys * 2B |     ...    |        |

* 4. KV对
| klen | vlen | key | val |
|  2B  |  2B  | ... | ... |

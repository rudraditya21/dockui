# Page selection and marking identities

List selections are remembered by identity across snapshots and reconciled against the currently filtered and sorted list. If the selected item is no longer visible, selection falls back to the nearest valid index. Marked items are pruned against the unfiltered inventory and remain independent of list order.

| Page | Selection identity | Marking identity |
| --- | --- | --- |
| Containers | Docker container ID; name fallback when an ID is unavailable | Container name |
| Images | Image ID | Image ID |
| Volumes | Volume name | Volume name |
| Networks | Docker network ID; name fallback when an ID is unavailable | Not supported |
| Compose | Project name | Not supported |
| System cleanup | Cleanup action value | Not supported |

Container and network name fallbacks keep selection usable with partial data and test snapshots that omit IDs.

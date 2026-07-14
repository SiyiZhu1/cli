# lark-slides xml_presentation.slide replace

## Purpose

Perform **block-level partial replacement** on a single page: do not cover the entire page, perform `block_replace` (whole block replacement) or `block_insert` (whole block insertion) according to the patch list. Suitable for scenarios where "you only want to add/replace one element and leave other elements unchanged".

> **Recommendation**: Prioritize using [`+replace-slide`](lark-slides-replace-slide.md) Shortcut - it will automatically inject `id` and `<content/>`. Directly calling this API needs to handle these two constraints yourself (see Notes 5 and 6).

## Order

```bash
lark-cli slides xml_presentation.slide replace --as user --params '<json_params>' --data '<json_data>'
```

## Parameter description

| Parameters | Type | Required | Description |
|------|------|------|------|
| `--params` | JSON string | Yes | Path parameters and query parameters |
| `--data` | JSON string | yes | patch list |

### params JSON structure

```json
{
  "xml_presentation_id": "slides_example_presentation_id",
  "slide_id": "slide_example_id",
  "revision_id": -1,
  "tid": "idMock"
}
```

| Field | Type | Required | Description |
|------|------|------|------|
| `xml_presentation_id` | string | yes | unique identification of the presentation |
| `slide_id` | string | Yes | The unique identifier of the page |
| `revision_id` | integer | No | Default `-1` (based on the latest version); pass the specific version number for optimistic locking |
| `tid` | string | No | Transaction ID, usually left blank |

### data JSON structure

```json
{
  "parts": [
    { "action": "block_replace", "block_id": "bab", "replacement": "<shape .../>" },
    { "action": "block_insert", "insertion": "<img .../>", "insert_before_block_id": "baa" }
  ]
}
```

| Field | Type | Required | Description |
|------|------|------|------|
| `parts` | array | Yes | patch list, length 1~200, executed sequentially |

### parts[] field (different by action)

This issue’s CLI documents two actions:

#### action = "block_replace" — Whole block replacement

| Field | Required | Description |
|------|------|------|
| `action` | Yes | Fixed `block_replace` |
| `block_id` | Yes | The 3-digit short element ID of the target block (read from the XML returned by `slide.get`) |
| `replacement` | Yes | New XML fragment, replacing the entire target block |

#### action = "block_insert" — insert the whole block

| Field | Required | Description |
|------|------|------|
| `action` | Yes | Fixed `block_insert` |
| `insertion` | Yes | The complete XML fragment to insert |
| `insert_before_block_id` | No | Insert before this block; if omitted, append to the end of the page |

## Usage example

### block_replace: Replace the entire content of a shape

```bash
lark-cli slides xml_presentation.slide replace --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id",
  "slide_id": "slide_example_id"
}' --data '{
  "parts": [
    {
      "action": "block_replace",
      "block_id": "bab",
"replacement": "<shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>New title</p></content></shape>"
    }
  ]
}'
```

### block_insert: Add a picture to an existing page

```bash
# Get file_token first
TOKEN=$(lark-cli slides +media-upload --file ./pic.png --presentation "$PID" --as user | jq -r '.data.file_token')

lark-cli slides xml_presentation.slide replace --as user --params "{
  \"xml_presentation_id\": \"$PID\",
  \"slide_id\": \"$SID\"
}" --data "$(jq -n --arg token "$TOKEN" '{
  parts: [
    {
      action: "block_insert",
      insertion: ("<img src=\"" + $token + "\" topLeftX=\"500\" topLeftY=\"100\" width=\"200\" height=\"150\"/>")
    }
  ]
}')"
```

### Atomic execution of multiple parts

```bash
lark-cli slides xml_presentation.slide replace --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id",
  "slide_id": "slide_example_id"
}' --data '{
  "parts": [
{"action":"block_replace","block_id":"bab","replacement":"<shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>New title</p></content></shape>"},
    {"action":"block_insert","insertion":"<img src=\"<file_token>\" topLeftX=\"700\" topLeftY=\"400\" width=\"180\" height=\"100\"/>"}
  ]
}'
```

## Return value

### success

```json
{
  "code": 0,
  "data": {
    "revision_id": 105
  },
  "msg": "success"
}
```

### Failure (if any part fails, the entire batch will not take effect)

On failure, a non-zero error code (such as 3350001) is returned. If the backend can locate the failed part, `data` may include:

```json
{
  "code": 3350001,
  "data": {
    "failed_part_index": 0,
    "failed_reason": "block not found"
  }
}
```

| Field | Type | Description |
|------|------|------|
| `data.revision_id` | integer | Returns the latest version number after the update on success |
| `data.failed_part_index` | integer | Index of the failed part in the `parts` array (starting from 0) |
| `data.failed_reason` | string | Reason for failure |

## Common mistakes

| Error code | Meaning | Solution |
|--------|------|----------|
| 3350001 | `block_id` does not exist in the current page, or the XML format/structure is wrong | Re-use `slide.get` to get the latest XML, confirm that `block_id` exists; check whether `replacement` / `insertion` is legal XML |
| 400 | `parts` length exceeds 200 | Split multiple calls |
| 3350002 | `revision_id` does not exist (older than the current version number) | Use `-1` or an actual `revision_id` |
| 400 | XML format error | `replacement` / `insertion` must be a legal XML fragment, tag closure + attribute quotation marks |
| 403 | Insufficient permissions | Requires `slides:presentation:update` or `slides:presentation:write_only` |

## Notes

1. **parts atomic transaction**: If any transaction fails, the entire batch will be rolled back, and there will be no intermediate state of "the first few transactions succeed and the last few transactions fail".
2. Obtaining **block_id**: Each block (shape, img, table, chart, whiteboard, etc.) in the XML returned by `slide.get` will have a 3-digit short element ID. Use this value to fill in `block_id` / `insert_before_block_id`.
3. **`<img>` must use file_token**: external link URL cannot be used - first [`slides +media-upload`](lark-slides-media-upload.md) to get the token.
4. **Field-level patch** is not possible: If you want to change a certain attribute of a block (for example, only change `topLeftX`), you must write the entire new XML using `block_replace`; the API does not support "changing only one field".
5. **`block_replace` requires the `replacement` root element to have `id="<block_id>"`**: a hard constraint of the underlying API, if missing it will return 3350001. It is recommended to use shortcut [`+replace-slide`](lark-slides-replace-slide.md) - it will automatically inject `id` into the `replacement` root element, and users do not need to add it themselves when writing XML.
6. **`<shape>` must have `<content/>` child element**: SML 2.0 schema requirement, missing also triggers 3350001. shortcut [`+replace-slide`](lark-slides-replace-slide.md) will automatically inject `<content/>`, you need to add it yourself if you want to directly adjust the underlying API.
7. **`<whiteboard>` returns structure without internal data**: The whiteboard block returned by `slide.get` only has outer tags and position attributes, and the SVG/Mermaid content will not be returned along with the XML. But `block_replace` can still force overwrite - just write the complete new whiteboard XML directly.
8. **Must do before execution**: `lark-cli schema slides.xml_presentation.slide.replace` to view the latest parameter structure.

## Related commands

- [slides +replace-slide](lark-slides-replace-slide.md) — block-level replacement shortcut (recommended, automatically injects id)
- [xml_presentation.slide get](lark-slides-xml-presentation-slide-get.md) — Read the original page and get the block short ID
- [slides +media-upload](lark-slides-media-upload.md) — Upload pictures and get file_token
- [lark-slides-edit-workflows.md](lark-slides-edit-workflows.md) — Read-modify-write closed loop + decision tree

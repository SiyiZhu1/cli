# lark-slides xml_presentation.slide get

## Purpose

Press `slide_id` to pull the XML content of a single page of the specified presentation (historical version can be specified). It is often used as the first step in the "read-modify-write" editing closed loop.

## Order

```bash
lark-cli slides xml_presentation.slide get --as user --params '<json_params>'
```

## Parameter description

| Parameters | Type | Required | Description |
|------|------|------|------|
| `--params` | JSON string | Yes | Path parameters and query parameters |

### params JSON structure

```json
{
  "xml_presentation_id": "slides_example_presentation_id",
  "slide_id": "slide_example_id",
  "revision_id": -1
}
```

| Field | Type | Required | Description |
|------|------|------|------|
| `xml_presentation_id` | string | yes | The unique identifier of the target presentation |
| `slide_id` | string | Yes | The unique identifier of the target page |
| `revision_id` | integer | No | Version number, `-1` means the latest version (default) |

## Usage example

### Read the latest version

```bash
lark-cli slides xml_presentation.slide get --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id",
  "slide_id": "slide_example_id"
}'
```

### Extract XML content only

```bash
lark-cli slides xml_presentation.slide get --as user \
  --params '{"xml_presentation_id":"slides_example_presentation_id","slide_id":"slide_example_id"}' \
  | jq -r '.data.slide.content'
```

### Read the specified historical version

```bash
lark-cli slides xml_presentation.slide get --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id",
  "slide_id": "slide_example_id",
  "revision_id": 42
}'
```

## Return value

```json
{
  "code": 0,
  "data": {
    "slide": {
      "slide_id": "slide_example_id",
      "content": "<slide id=\"slide_example_id\"><style/><data>...</data></slide>"
    },
    "revision_id": 100
  },
  "msg": "success"
}
```

| Field | Type | Description |
|------|------|------|
| `data.slide.slide_id` | string | Page unique identifier |
| `data.slide.content` | string | Complete XML of the page (`<slide>` root node, excluding xmlns) |
| `data.revision_id` | integer | The version number read this time can be used for optimistic locking of subsequent replace |

## Common mistakes

| Error code | Meaning | Solution |
|--------|------|----------|
| 404 | Presentation or page does not exist | Check `xml_presentation_id` / `slide_id` |
| 403 | Insufficient permissions | Requires `slides:presentation:read` scope and access to the PPT |
| 400 | `revision_id` does not exist | An invalid version number was passed, use `-1` or a real version number |

## Notes

1. **Must be done before execution**: `lark-cli schema slides.xml_presentation.slide.get` to view the latest parameter structure
2. **block_id extraction**: The `id` attribute of each top-level block (shape, img, table, chart, whiteboard, etc.) returned in XML is `block_id`, which is usually a 3-character short code, such as `<shape id="bUn" ...>`. Use the following command to list all block_ids of the current page:

   ```bash
   lark-cli slides xml_presentation.slide get --as user \
     --params "{\"xml_presentation_id\":\"$PID\",\"slide_id\":\"$SID\"}" \
     | jq -r '.data.slide.content' | grep -oE 'id="[^"]+"' | sed 's/id="//;s/"//'
   ```

## Related commands

- [slides +replace-slide](lark-slides-replace-slide.md) — block-level replacement shortcut (recommended)
- [xml_presentation.slide replace](lark-slides-xml-presentation-slide-replace.md) — Low-level replace API reference
- [xml_presentations get](lark-slides-xml-presentations-get.md) — Read the entire PPT
- [lark-slides-edit-workflows.md](lark-slides-edit-workflows.md) — read-modify-write closed loop

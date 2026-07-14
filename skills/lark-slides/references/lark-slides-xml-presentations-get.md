# lark-slides xml_presentations get

## Purpose

Read the complete XML content information of Feishu Slideshow (PPT) presentation.

## Order

```bash
lark-cli slides xml_presentations get --as user --params '<json_params>'
```

## Parameter description

| Parameters | Type | Required | Description |
|------|------|------|------|
| `--params` | JSON string | Yes | Path parameters and query parameters, the structure is subject to schema |

### params JSON structure

```json
{
  "xml_presentation_id": "slides_example_presentation_id",
  "revision_id": -1
}
```

| Field | Type | Required | Description |
|------|------|------|------|
| `xml_presentation_id` | string | is | a unique identifier for the presentation |
| `revision_id` | integer | No | Version number, `-1` means the latest version |

## Usage example

### Basic example

```bash
lark-cli slides xml_presentations get --as user --params '{"xml_presentation_id":"slides_example_presentation_id"}'
```

### Combined with jq formatted output

```bash
lark-cli slides xml_presentations get --as user --params '{"xml_presentation_id":"slides_example_presentation_id"}' | jq -r '.data.xml_presentation.content'
```

### Save to file

```bash
lark-cli slides xml_presentations get --as user --params '{"xml_presentation_id":"slides_example_presentation_id"}' > presentation_data.json
```

## Return value

Returns the presentation's complete information on success:

```json
{
  "code": 0,
  "data": {
    "xml_presentation": {
      "presentation_id": "slides_example_presentation_id",
      "revision_id": 1,
      "content": "<presentation xmlns=\"http://www.larkoffice.com/sml/2.0\" height=\"540\" width=\"960\">...</presentation>"
    }
  },
  "msg": "success"
}
```

### Return field description

| Field | Type | Description |
|------|------|------|
| `data.xml_presentation.presentation_id` | string | Presentation unique identifier |
| `data.xml_presentation.revision_id` | integer | version number |
| `data.xml_presentation.content` | string | Complete content in XML format |

## Common mistakes

| Error code | Meaning | Solution |
|--------|------|----------|
| 404 | Presentation does not exist | Check if `xml_presentation_id` is correct |
| 403 | Insufficient permissions | Check if you have the `slides:presentation:read` scope, or if you have access rights |
| 400 | Parameter format error | Make sure `--params` is a legal JSON string |

## Notes

1. **Must do before execution**: Use `lark-cli schema slides.xml_presentations.get` to view the latest parameter structure
2. The returned XML is in the `data.xml_presentation.content` field
3. If you only need part of the information, you can use tools such as `jq` to filter the returned results.
4. It is recommended to save the obtained XML as a file for subsequent editing or backup.

## Related commands

- [slides +create](lark-slides-create.md) - Create a blank PPT
- [xml_presentation.slide create](lark-slides-xml-presentation-slide-create.md) - Add slide page
- [xml_presentation.slide delete](lark-slides-xml-presentation-slide-delete.md) - Delete the slide page

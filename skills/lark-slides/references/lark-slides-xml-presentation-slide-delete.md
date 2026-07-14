# lark-slides xml_presentation.slide delete

## Purpose

Deletes the slide page from the specified XML presentation.

## Order

```bash
lark-cli slides xml_presentation.slide delete --as user --params '<json_params>'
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
  "revision_id": -1,
  "tid": "idMock"
}
```

| Field | Type | Required | Description |
|------|------|------|------|
| `xml_presentation_id` | string | is | a unique identifier for the presentation |
| `slide_id` | string | Yes | The unique identifier of the slide to be deleted |
| `revision_id` | integer | No | Presentation version number, `-1` means the latest version |
| `tid` | string | no | transaction ID of the lock |

## Usage example

### Delete the specified slide

```bash
lark-cli slides xml_presentation.slide delete --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id",
  "slide_id": "slide_example_id"
}'
```

### Combined with query deletion (using jq)

```bash
# First read the XML content and confirm the page to be deleted
lark-cli slides xml_presentations get --as user --params '{"xml_presentation_id":"slides_example_presentation_id"}' | jq -r '.data.xml_presentation.content'

# Then delete by known slide_id
lark-cli slides xml_presentation.slide delete --as user --params '{"xml_presentation_id":"slides_example_presentation_id","slide_id":"slide_example_id"}'
```

## Return value

Deletion confirmation message is returned when successful:

```json
{
  "code": 0,
  "data": {
    "revision_id": 100
  },
  "msg": "success"
}
```

### Return field description

| Field | Type | Description |
|------|------|------|
| `data.revision_id` | integer | The latest version number after deletion |

## Common mistakes

| Error code | Meaning | Solution |
|--------|------|----------|
| 404 | Presentation does not exist | Check if `xml_presentation_id` is correct |
| 404 | Slide does not exist | Check if `slide_id` is correct, or the slide has been deleted |
| 400 | Unable to delete unique slide | Presentation retains at least one slide |
| 403 | Insufficient permissions | Check if you have `slides:presentation:update` or `slides:presentation:write_only` scope |

## Notes

1. **Must do before execution**: Use `lark-cli schema slides.xml_presentation.slide.delete` to view the latest parameter structure
2. **Irreversible deletion**: The deletion operation cannot be undone, please make sure you have backed up important content.
3. **Keep at least one page**: The presentation must keep at least one slide. If you delete the last page, an error will be reported.
4. **Version Control**: If you rely on version number concurrency control, confirm `revision_id` before deleting it.
5. **Get slide_id**: Please save the return value when creating the slide; the server-side short ID cannot be directly deduced solely from the XML returned by `get`

## How to get slide_id

### Method 1: Save when creating

```bash
lark-cli slides xml_presentation.slide create --as user --params '{"xml_presentation_id":"slides_example_presentation_id"}' --data '{
  "slide": {
"content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data><shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>New page</p></content></shape></data></slide>"
  }
}'
```

The `slide_id` in the returned result is the value required for subsequent deletion.

## Batch deletion suggestions

If you need to delete multiple slides, it is recommended to organize the `slide_id` list to be deleted first, and then delete them one by one:

```bash
for slide_id in sld_a sld_b sld_c; do
  lark-cli slides xml_presentation.slide delete --as user --params "{\"xml_presentation_id\":\"slides_example_presentation_id\",\"slide_id\":\"$slide_id\"}"
done
```

## Related commands

- [slides +create](lark-slides-create.md) - Create a blank PPT
- [xml_presentations get](lark-slides-xml-presentations-get.md) - Read PPT content
- [xml_presentation.slide create](lark-slides-xml-presentation-slide-create.md) - Add slide page

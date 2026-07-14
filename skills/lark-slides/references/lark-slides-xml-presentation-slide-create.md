# lark-slides xml_presentation.slide create

## Purpose

Create a new slide page in the specified XML presentation, usually used to supplement the blank PPT created by `slides +create` page by page.

## Order

```bash
lark-cli slides xml_presentation.slide create --as user --params '<json_params>' --data '<json_data>'
```

## Parameter description

| Parameters | Type | Required | Description |
|------|------|------|------|
| `--params` | JSON string | Yes | Path parameters and query parameters |
| `--data` | JSON string | Yes | Request body, containing new page content |

### params JSON structure

```json
{
  "xml_presentation_id": "slides_example_presentation_id",
  "revision_id": -1,
  "tid": "idMock"
}
```

| Field | Type | Required | Description |
|------|------|------|------|
| `xml_presentation_id` | string | is | the unique identifier of the target presentation |
| `revision_id` | integer | No | Presentation version number, `-1` means the latest version |
| `tid` | string | no | transaction ID of the lock |

### data JSON structure

```json
{
  "slide": {
    "slide_id": "slide_example_id",
    "content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\">...</slide>"
  },
  "before_slide_id": "slide_before_target"
}
```

| Field | Type | Required | Description |
|------|------|------|------|
| `slide.slide_id` | string | No | Slide page short ID |
| `slide.content` | string | no | XML content for the new slide |
| `before_slide_id` | string | No | Insert before the specified page |

## slide XML structure

`slide.content` is a complete `<slide>` element, following SML 2.0 Schema:

```xml
<slide xmlns="http://www.larkoffice.com/sml/2.0">
  <data>
    <shape type="text" topLeftX="80" topLeftY="80" width="800" height="120">
      <content textType="title">
<p>Title</p>
      </content>
    </shape>
  </data>
</slide>
```

For detailed formats, please refer to [xml-format-guide.md](xml-format-guide.md) and [xml-schema-quick-ref.md](xml-schema-quick-ref.md).

## Usage example

### Add slide at the end

```bash
lark-cli slides xml_presentation.slide create --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id"
}' --data '{
  "slide": {
"content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data><shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>New page title</p></content></shape><shape type=\"text\" topLeftX=\"80\" topLeftY=\"200\" width=\"800\" height=\"180\"><content textType=\"body\"><p>Content text</p></content></shape></data></slide>"
  }
}'
```

### Insert slide before specified page

```bash
lark-cli slides xml_presentation.slide create --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id"
}' --data '{
  "slide": {
"content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data><shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>Inserted title page</p></content></shape></data></slide>"
  },
  "before_slide_id": "slide_before_target"
}'
```

### Slides with graphic elements

```bash
lark-cli slides xml_presentation.slide create --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id"
}' --data '{
  "slide": {
"content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data><shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"520\" height=\"120\"><content textType=\"title\"><p>Data display</p></content></shape><shape type=\"rect\" topLeftX=\"700\" topLeftY=\"100\" width=\"200\" height=\"150\"><fill><fillColor color=\"rgb(100, 149, 237)\"/></fill></shape></data></slide>"
  }
}'
```

### Read XML from file

```bash
#Create the slide.xml file first
cat > slide.xml << 'EOF'
<slide xmlns="http://www.larkoffice.com/sml/2.0">
  <data>
    <shape type="text" topLeftX="80" topLeftY="80" width="800" height="120">
      <content textType="title">
<p>Load from file</p>
      </content>
    </shape>
    <shape type="text" topLeftX="80" topLeftY="200" width="800" height="180">
      <content textType="body">
<p>This is the slide content read from the file</p>
      </content>
    </shape>
  </data>
</slide>
EOF

# Then create the slideshow
lark-cli slides xml_presentation.slide create --as user \
  --params '{"xml_presentation_id":"slides_example_presentation_id"}' \
  --data "$(jq -n --arg content "$(cat slide.xml)" '{slide:{content:$content}}')"
```

## Return value

Returns the created slide information on success:

```json
{
  "code": 0,
  "data": {
    "slide_id": "slide_example_id",
    "revision_id": 100
  },
  "msg": "success"
}
```

### Return field description

| Field | Type | Description |
|------|------|------|
| `data.slide_id` | string | The unique identifier of the new slide |
| `data.revision_id` | integer | The latest version number of the presentation |

## The slide element can have child elements

| Element | Description |
|------|------|
| `<style>` | Page style (background fill) |
| `<data>` | Graphic element container (shape, img, table, chart, whiteboard, etc.) |
| `<note>` | Speaker Notes |

> [!IMPORTANT]
> **Local images must be uploaded first**: `xml_presentation.slide.create` does not recognize the `@./local.png` placeholder (that is syntactic sugar for `+create --slides`). When directly calling this interface to add a new page with pictures, you must first use [`slides +media-upload`](lark-slides-media-upload.md) to get the `file_token`, and then write it into `<img src="<file_token>">`.
>
> If you are building a PPT with pictures from scratch, ** it is strongly recommended to use [`slides +create --slides '[...]'`](lark-slides-create.md#local picture path-placeholder)** to do it in one step (automatic upload + replacement token).

## Common mistakes

| Error code | Meaning | Solution |
|--------|------|----------|
| 404 | Presentation does not exist | Check if `xml_presentation_id` is correct |
| 400 | XML format error | Check if `slide.content` is a complete `<slide>` element |
| 400 | Request body structure error | Check whether it is packaged by `slide.content` and `before_slide_id` |
| 403 | Insufficient permissions | Check if you have `slides:presentation:update` or `slides:presentation:write_only` scope |
| 3350001 | XML is not well-formed or server-side parameter validation fails | Check unescaped characters first: text `Q&A -> Q&A`, text `<` / `>` written as `<` / `>`, attribute URL `a=1&b=2 -> a=1&b=2` |

## Notes

1. **Must do before execution**: Use `lark-cli schema slides.xml_presentation.slide.create` to view the latest parameter structure
2. **slide.content format**: must be the complete `<slide>` element, not the entire presentation
3. **Namespace recommendation**: The protocol standard should be written with `xmlns`, such as `<slide xmlns="http://www.larkoffice.com/sml/2.0">`; the current server implementation may be compatible with input without `xmlns`, but this is not a protocol guarantee
4. **fill / border writing**: Use `<fill><fillColor color="..."/></fill>` for color filling, and `<border color="..." width="2"/>` for borders.
5. **Insertion position**: Specify the insertion target through `before_slide_id` instead of `position`
6. **JSON Escape**: If you inline XML directly, double quotes need to be escaped correctly
7. **Suggestion**: Use `xml_presentations.get` to get the existing structure before adding a new page

## Add suggestions in batches

If you need to add multiple slides, it is recommended to clarify the `before_slide_id` of each page first, or directly add them page by page in the final order:

```bash
#!/bin/bash

PRESENTATION_ID="slides_example_presentation_id"

declare -a slides=(
'<slide xmlns="http://www.larkoffice.com/sml/2.0"><data><shape type="text" topLeftX="80" topLeftY="80" width="800" height="120"><content textType="title"><p>Page 1</p></content></shape></data></slide>'
'<slide xmlns="http://www.larkoffice.com/sml/2.0"><data><shape type="text" topLeftX="80" topLeftY="80" width="800" height="120"><content textType="title"><p>Page 2</p></content></shape></data></slide>'
'<slide xmlns="http://www.larkoffice.com/sml/2.0"><data><shape type="text" topLeftX="80" topLeftY="80" width="800" height="120"><content textType="title"><p>Page 3</p></content></shape></data></slide>'
)

for slide_xml in "${slides[@]}"; do
  payload=$(jq -n --arg content "$slide_xml" '{slide:{content:$content}}')
  lark-cli slides xml_presentation.slide create --as user --params "{\"xml_presentation_id\":\"$PRESENTATION_ID\"}" --data "$payload"
done
```

## Related commands

- [slides +create](lark-slides-create.md) - Create a blank PPT
- [xml_presentations get](lark-slides-xml-presentations-get.md) - Read PPT content
- [xml_presentation.slide delete](lark-slides-xml-presentation-slide-delete.md) - Delete the slide page
- [xml-format-guide.md](xml-format-guide.md) - XML format detailed specification
- [xml-schema-quick-ref.md](xml-schema-quick-ref.md) - Schema Quick Reference

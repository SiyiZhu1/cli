# Complete operation example

This document provides calling examples consistent with the CLI schema, and the XML content follows [slides_xml_schema_definition.xml](slides_xml_schema_definition.xml).

> **Important**: Please use `slides +create` first to create PPT; please use `xml_presentation.slide.create` to add actual page content page by page.

## Table of contents

- [Example 1: Create a blank presentation using Shortcut](#example-1-use-shortcut-create a blank presentation)
- [Example 2: Add the first page after creation](#Example-2-Add the first page after creation)
- [Example 3: Read XML content](#example-3-read-xml-content)
- [Example 4: Insert a new slide before the specified page](#Example-4-Insert a new slide before the specified page)
- [Example 5: Delete slides](#example-5-delete slides)
- [Example 6: Add a page after reading XML from a file](#Example-6-Add a page after reading-xml-from a file)
- [Example 7: +replace-slide + block_insert Add image to existing page](#Example-7-replace-slide--block_insert-Add image to existing page)
- [Example 8: +replace-slide + block_replace replace a block](#example-8-replace-slide--block_replace-replace a block)

## Example 1: Create a blank presentation using Shortcut

```bash
lark-cli slides +create --title "Project Report"
```

Expected return structure:

```json
{
  "data": {
    "xml_presentation_id": "slides_example_presentation_id",
"title": "Project Report",
    "revision_id": 1
  }
}
```

## Example 2: Add the first page after creation

```bash
PRESENTATION_ID=$(lark-cli slides +create --title "Quarterly Review" | jq -r '.data.xml_presentation_id')

lark-cli slides xml_presentation.slide create --as user --params "{\"xml_presentation_id\":\"$PRESENTATION_ID\"}" --data '{
  "slide": {
"content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><style><fill><fillColor color=\"rgb(245, 245, 245)\"/></fill></style><data><shape type=\"text\" topLeftX=\"80\" topLeftY=\"72\" width=\"760\" height=\"90\"><content textType=\"title\"><p>2024 Q3 Quarterly Review</p></content></shape><shape type=\"text\" topLeftX=\"80\" topLeftY=\"190\" width=\"520\" height=\"220\"><content textType=\"body\"><p>Key conclusions</p><ul><li><p>Revenue increased by 30%</p></li><li><p>All key projects are online</p></li><li><p>User satisfaction continues to improve</p></li></ul></content></shape><shape type=\"rect\" topLeftX=\"660\" topLeftY=\"180\" width=\"180\" height=\"140\"><fill><fillColor color=\"rgba(100, 149, 237, 0.25)\"/></fill><border color=\"rgb(100, 149, 237)\" width=\"2\"/></shape></data><note><content textType=\"body\"><p>When telling, give a conclusion first and then add data. </p></content></note></slide>"
  }
}'
```

## Example 3: Read XML content

```bash
lark-cli slides xml_presentations get --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id"
}'
```

Extract XML content:

```bash
lark-cli slides xml_presentations get --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id"
}' | jq -r '.data.xml_presentation.content'
```

Expected return structure:

```json
{
  "code": 0,
  "data": {
    "xml_presentation": {
      "presentation_id": "slides_example_presentation_id",
      "revision_id": 3,
      "content": "<presentation xmlns=\"http://www.larkoffice.com/sml/2.0\" height=\"540\" width=\"960\">...</presentation>"
    }
  },
  "msg": "success"
}
```

## Example 4: Insert a new slide before the specified page

```bash
lark-cli slides xml_presentation.slide create --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id"
}' --data '{
  "slide": {
"content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data><shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>New page</p></content></shape><shape type=\"text\" topLeftX=\"80\" topLeftY=\"200\" width=\"800\" height=\"180\"><content textType=\"body\"><p>This is the text of the new page </p></content></shape></data></slide>"
  },
  "before_slide_id": "sld_before_target"
}'
```

Expected return structure:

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

## Example 5: Delete slide

```bash
lark-cli slides xml_presentation.slide delete --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id",
  "slide_id": "slide_example_id"
}'
```

Expected return structure:

```json
{
  "code": 0,
  "data": {
    "revision_id": 101
  },
  "msg": "success"
}
```

## Example 6: Adding pages after reading XML from file

Prepare `slide.xml` first:

```xml
<slide xmlns="http://www.larkoffice.com/sml/2.0">
  <data>
    <shape type="text" topLeftX="80" topLeftY="80" width="800" height="120">
      <content textType="title">
<p>Load from file</p>
      </content>
    </shape>
  </data>
</slide>
```

First create the presentation:

```bash
PRESENTATION_ID=$(lark-cli slides +create --title "Add page from file" | jq -r '.data.xml_presentation_id')
```

Then use `jq` to assemble the request body and add the page from the file:

```bash
lark-cli slides xml_presentation.slide create --as user \
  --params "{\"xml_presentation_id\":\"$PRESENTATION_ID\"}" \
  --data "$(jq -n --arg content "$(cat slide.xml)" '{slide:{content:$content}}')"
```

## Example 7: +replace-slide + block_insert Add image to existing page

If you just want to add a picture to an existing page without moving other elements - use shortcut `+replace-slide` and `block_insert` to append to the end of the page (or use `insert_before_block_id` to specify the position).

```bash
PID="slides_example_presentation_id"
SID="slide_example_id"

# 1. Upload the image and get file_token
TOKEN=$(lark-cli slides +media-upload --file ./pic.png --presentation "$PID" --as user \
  | jq -r '.data.file_token')

# 2. block_insert to the end of the page (omit insert_before_block_id)
# Note: <img .../> is a self-closing tag, and the CLI will not expand it (only <shape/> will be filled with <content/>)
lark-cli slides +replace-slide --as user \
  --presentation "$PID" --slide-id "$SID" \
  --parts "$(jq -n --arg token "$TOKEN" \
    '[{action:"block_insert",insertion:("<img src=\""+$token+"\" topLeftX=\"500\" topLeftY=\"100\" width=\"200\" height=\"150\"/>")}]')"
```

Expected return:

```json
{
  "ok": true,
  "data": {
    "xml_presentation_id": "slides_example_presentation_id",
    "slide_id": "slide_example_id",
    "parts_count": 1,
    "revision_id": 102
  }
}
```

## Example 8: +replace-slide + block_replace replace a block

Given the 3-digit short element ID of a certain block (read from the XML returned by `slide.get`), replace the entire block. The `id` of the `replacement` root element will be automatically injected as `block_id` by the CLI, no need to write it manually; if the `<shape/>` self-closing form is written, the CLI will also automatically fill in `<content/>`.

```bash
lark-cli slides +replace-slide --as user \
  --presentation slides_example_presentation_id \
  --slide-id slide_example_id \
  --parts '[
    {
      "action": "block_replace",
      "block_id": "bab",
"replacement": "<shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>New title</p></content></shape>"
    }
  ]'
# The replacement root element actually sent by CLI will have id="bab", even if it is omitted in handwriting
```

On failure (error 3350001, the CLI gives a hint in the error field):

```json
{
  "ok": false,
  "error": {
    "type": "api",
    "code": 3350001,
    "message": "API error: [3350001] invalid param",
    "hint": "common causes: (1) block_id not found in current slide ..."
  }
}
```

The entire batch is treated as an atomic transaction. If any part fails, the entire batch will not take effect; press `failed_part_index` to position and correct and resend.

## Common processing techniques

### Get the latest revision_id

```bash
lark-cli slides xml_presentations get --as user --params '{
  "xml_presentation_id": "slides_example_presentation_id"
}' | jq '.data.xml_presentation.revision_id'
```

### Insert multiple pages in batches

```bash
#!/bin/bash

PRESENTATION_ID="slides_example_presentation_id"

slides=(
'<slide xmlns="http://www.larkoffice.com/sml/2.0"><data><shape type="text" topLeftX="80" topLeftY="80" width="800" height="120"><content textType="title"><p>Page 1</p></content></shape></data></slide>'
'<slide xmlns="http://www.larkoffice.com/sml/2.0"><data><shape type="text" topLeftX="80" topLeftY="80" width="800" height="120"><content textType="title"><p>Page 2</p></content></shape></data></slide>'
)

for slide_xml in "${slides[@]}"; do
  payload=$(jq -n --arg content "$slide_xml" '{slide:{content:$content}}')
  lark-cli slides xml_presentation.slide create --as user --params "{\"xml_presentation_id\":\"$PRESENTATION_ID\"}" --data "$payload"
done
```

### Local validation XML basic syntax

```bash
xmllint --noout presentation.xml
```

### Real example

- [slides_demo.xml](slides_demo.xml) provides a more complete page example, including `theme`, gradient fill, pictures, icons and notes.

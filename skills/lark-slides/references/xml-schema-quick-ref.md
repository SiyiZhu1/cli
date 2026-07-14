# XML Schema Quick Reference

This document is a condensed version of [slides_xml_schema_definition.xml](slides_xml_schema_definition.xml); if the two are inconsistent, the original XSD text shall prevail.

## The most important rule

1. The protocol standard should be written using `<presentation xmlns="http://www.larkoffice.com/sml/2.0">`; the current server implementation may be compatible with input without `xmlns`, but this is not a protocol guarantee
2. The direct child elements of `<presentation>` are only `<title>`, `<theme>`, `<slide>`
3. The direct child elements of `<slide>` are only `<style>`, `<data>`, and `<note>`
4. The text in the page is usually expressed through `<content>` instead of hanging `<title>` and `<body>` directly under `<slide>`

## Minimal usable example

```xml
<?xml version="1.0" encoding="UTF-8"?>
<presentation xmlns="http://www.larkoffice.com/sml/2.0" width="960" height="540">
  <slide>
    <data>
      <shape type="text" topLeftX="80" topLeftY="80" width="800" height="120">
        <content textType="title">
<p>Title</p>
        </content>
      </shape>
    </data>
  </slide>
</presentation>
```

## presentation root element

| Properties | Required | Description |
|------|------|------|
| `width` | Yes | Presentation width, positive integer |
| `height` | Yes | Presentation height, positive integer |
| `id` | No | Presentation ID |

**Child elements:** `<title>?`, `<theme>?`, `<slide>+`

## slide element

| Properties | Required | Description |
|------|------|------|
| `id` | No | Slide ID |

**Child element:**
- `<style>?` - page style, currently `<fill>` can be placed
- `<data>?` - page element container, can hold `shape`, `line`, `polyline`, `img`, `table`, `icon`, `chart`, `whiteboard`, `undefined`
- `<note>?` - Speaker notes, `<content>` can be placed inside

## theme and text type

`title`, `headline`, `sub-headline`, `body` and `caption` in XSD mainly appear in:

- `<theme><textStyles>...</textStyles></theme>`, as the theme text style
- In `<content textType="...">`, the text type as the content

The schema default values ​​for `textStyles` are as follows:

| textType | Default font size |
|----------|----------|
| `title` | 54 |
| `headline` | 38 |
| `sub-headline` | 32 |
| `body` | 16 |
| `caption` | 12 |

## content content model

`<content>` can appear in `shape`, `table/td`, `note`. Common attributes include:

| Properties | Description |
|------|------|
| `textType` | `title` / `headline` / `sub-headline` / `body` / `caption` |
| `textAlign` | Text alignment |
| `lineSpacing` | Line spacing, schema default `multiple:1.5` |
| `fontSize` | Font size |
| `fontFamily` | Font |
| `color` | Font color |
| `bold` / `italic` / `underline` / `strikethrough` | Text style |

Child elements of `<content>` can only be:

- `<p>`
- `<ul>`
- `<ol>`

### content example

```xml
<content textType="body" textAlign="left">
<p>Text content <strong>Bold</strong> <em>Italic</em> <a href="https://example.com">Links</a></p>
  <ul>
<li><p>List item 1</p></li>
<li><p>List item 2</p></li>
  </ul>
</content>
```

## data common elements

### shape

```xml
<shape type="rect" topLeftX="120" topLeftY="120" width="240" height="120">
  <fill>
    <fillColor color="rgb(100, 149, 237)"/>
  </fill>
  <border color="rgb(0, 0, 0)" width="2"/>
</shape>
```

| Properties | Required | Description |
|------|------|------|
| `type` | Yes | Shape type, `text` represents text box |
| `topLeftX` | Yes | X coordinate of the upper left corner |
| `topLeftY` | Yes | Y coordinate of the upper left corner |
| `width` | Yes | Width |
| `height` | Yes | Height |
| `rotation` | No | Rotation angle |

### line

```xml
<line startX="120" startY="120" endX="420" endY="120">
  <border color="rgb(43, 47, 54)" width="2"/>
</line>
```

### img

```xml
<img src="file_token_or_url" topLeftX="80" topLeftY="120" width="320" height="180"/>
```

`src` only supports: `file_token` returned by `slides +media-upload`, or `@<local path>` placeholder (only `+create --slides` automatically uploads and replaces). **The use of http(s) external link URLs is prohibited** - Feishu slides rendering end will not proxy external link images, and external link src is usually not displayed in PPT. For details about local images, see [lark-slides-create.md](lark-slides-create.md#local image path-placeholder) / [lark-slides-media-upload.md](lark-slides-media-upload.md).

> **Note**: `width`/`height` is the display size after **cropping**. When the proportion is inconsistent with the original image, it will be automatically cropped (cannot be turned off by attributes). If you want to avoid cropping, just set `width:height` to align with the original image proportion.

### icon

```xml
<icon iconType="iconpark/Base/setting.svg" topLeftX="80" topLeftY="120" width="32" height="32"/>
```

`iconType` must come from a verified IconPark path. When you need a semantic icon, run `scripts/iconpark_tool.py search --query "<semantic>"` first. Do not spell the path from memory. See [iconpark.md](iconpark.md) for more rules.

### whiteboard

```xml
<!-- SVG mode: <chart> Unsupported charts or custom visual or decorative elements -->
<whiteboard topLeftX="580" topLeftY="120" width="340" height="280">
  <svg xmlns="http://www.w3.org/2000/svg">
    <rect x="60" y="80" width="40" height="140" rx="3" fill="rgba(59,130,246,0.85)"/>
    <text x="80" y="238" text-anchor="middle" font-size="11" fill="rgba(100,116,139,1)">ABC</text>
  </svg>
</whiteboard>

<!-- Mermaid mode: structured charts such as flow charts, sequence diagrams, etc. -->
<whiteboard topLeftX="72" topLeftY="100" width="816" height="340">
  <mermaid>
    <![CDATA[
      flowchart LR
A[Start] --> B{Judgment}
B -- Yes --> C[Execute]
B -- No --> D[End]
    ]]>
  </mermaid>
</whiteboard>
```

SVG mode: `<svg>` needs to be declared `xmlns="http://www.w3.org/2000/svg"`, the content size is determined by the bounding box of the child element; `width`/`height`/`viewBox` does not affect rendering, `viewBox` needs to be declared only when the element uses a percentage attribute value. \
Mermaid mode: The content is wrapped with `<![CDATA[...]]>` to prevent characters such as `[`, `>`, `-->` from damaging XML parsing. \
For detailed usage, see [lark-slides-whiteboard.md](lark-slides-whiteboard.md).

## Color and style

### fill

```xml
<fill>
  <fillColor color="rgb(255, 0, 0)"/>
</fill>
```

### border

```xml
<border color="rgb(43, 47, 54)" width="2" dashArray="solid"/>
```

### Color format

```xml
<fillColor color="rgb(255, 0, 0)"/>
<fillColor color="rgba(255, 0, 0, 0.5)"/>
<fillColor color="linear-gradient(90deg, rgb(255,0,0) 0%, rgb(0,0,255) 100%)"/>
<fillColor color="radial-gradient(circle at 50% 50%, rgb(255,0,0) 0%, rgb(0,0,255) 100%)"/>
```

> **Note**: Gradient colors must use `rgba()` format with percentage stops, for example `linear-gradient(135deg,rgba(30,60,114,1) 0%,rgba(59,130,246,1) 100%)`. Using `rgb()` or omitting a stop will cause the server to fall back to white. This rule applies to both page background and shape fill.

### Page background

```xml
<!-- Solid color background -->
<slide>
  <style>
    <fill>
      <fillColor color="rgb(245, 245, 245)"/>
    </fill>
  </style>
</slide>

<!-- Gradient background (must use rgba + percentage stops) -->
<slide>
  <style>
    <fill>
      <fillColor color="linear-gradient(135deg,rgba(30,60,114,1) 0%,rgba(59,130,246,1) 100%)"/>
    </fill>
  </style>
</slide>
```

## Note example

```xml
<note>
  <content textType="body">
<p>These are speaker notes. </p>
  </content>
</note>
```

## Detailed reference

- [slides_xml_schema_definition.xml](slides_xml_schema_definition.xml)
- [xml-format-guide.md](xml-format-guide.md)
- [examples.md](examples.md)
- [slides_demo.xml](slides_demo.xml)

## Schema version information

- **Version**: 2.0.0
- **Namespace**: http://www.larkoffice.com/sml/2.0
- **Release Date**: 2025-11-03

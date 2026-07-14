# slides +replace-slide (block-level replacement/insert)

> **Prerequisite:** Read [`../lark-shared/SKILL.md`](../../lark-shared/SKILL.md) first to understand authentication, global parameters and security rules.

Perform block-level replacement or insertion on the specified slide. Edit the main path of an existing PPT - `slide_id` remains unchanged, the page order does not change, and only affects the specified block.

Compared to calling `xml_presentation.slide.replace` directly, this shortcut has four additional values:

1. `--presentation` accepts `xml_presentation_id` / `/slides/` URL / `/wiki/` URL (wiki automatically parses);
2. The `replacement` root element `id="<block_id>"` of `block_replace` is automatically injected by the CLI - a hard constraint of the underlying API (returns 3350001 if not injected); you need to add it yourself if you directly call the native API, but it is automatically injected when using Shortcut;
3. The `<shape>` element is automatically injected by the CLI when it lacks the `<content/>` child element - SML 2.0 schema requires that each `<shape>` must have a `<content/>` child element, and the lack of it will also trigger 3350001; the self-closing `<shape .../>` will also be automatically expanded into `<shape ...><content/></shape>`;
4. Provide context-aware hints when the 3350001 error occurs to help the AI ​​agent and users quickly locate the cause.

## Order

```bash
# block_insert: Append a new element at the end of the page
lark-cli slides +replace-slide --as user \
  --presentation slidesXXXXXXXXXXXXXXXXXXXXXX \
  --slide-id pfG \
  --parts '[{"action":"block_insert","insertion":"<shape type=\"rect\" topLeftX=\"500\" topLeftY=\"100\" width=\"200\" height=\"100\"/>"}]'

# block_replace: If a certain block id is known, replace the entire block (the replacement root id is automatically injected as bUn)
lark-cli slides +replace-slide --as user \
  --presentation slidesXXXXXXXXXXXXXXXXXXXXXX \
  --slide-id pfG \
--parts '[{"action":"block_replace","block_id":"bUn","replacement":"<shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>New title</p></content></shape>"}]'

# Large --parts takes files or stdin (auto-gen command does not support @file, but shortcut does)
lark-cli slides +replace-slide --as user \
  --presentation $PID --slide-id $SID --parts @parts.json
cat parts.json | lark-cli slides +replace-slide --as user \
  --presentation $PID --slide-id $SID --parts -

# Pass the wiki URL directly (CLI automatically get_node → get the real xml_presentation_id)
lark-cli slides +replace-slide --as user \
  --presentation "https://xxx.feishu.cn/wiki/wikcnXXXXXX" --slide-id pfG \
  --parts '[{"action":"block_insert","insertion":"<shape type=\"rect\" width=\"100\" height=\"100\"/>"}]'

# Preview (without actual call)
lark-cli slides +replace-slide --as user \
  --presentation $PID --slide-id $SID --parts "$PARTS" --dry-run
```

## Parameters

| Parameters | Required | Description |
|------|------|------|
| `--presentation` | Yes | `xml_presentation_id`, `/slides/<token>` URL, or `/wiki/<token>` URL |
| `--slide-id` | Yes | Page ID (available through `xml_presentation.slide.get` / `xml_presentations.get`) |
| `--parts` | Yes | JSON array (`[{...}, ...]`), up to 200 items at a time. Supports `@<file>` and `-` (stdin) reading |
| `--revision-id` | No | Base version number; the default `-1` means execution based on the latest version; when passing a specific version number, the server will execute based on this version; ** Passing a non-existent version number (exceeding the current revision) returns 3350002** |
| `--tid` | No | Concurrent transaction ID; only used for multi-person collaboration long transactions, leave blank for a single single call |

## parts element structure

> **Limitations**: Maximum 200 entries; `block_replace` and `block_insert` can be mixed in the same batch. **Other actions (including `str_replace`) CLI will directly report an error and reject**.

Each part takes different fields according to `action`:

### action = `block_replace`

| Field | Required | Description |
|------|------|------|
| `action` | Yes | `"block_replace"` |
| `block_id` | Yes | The 3-digit short element ID of the target block (read from the XML returned by `slide.get`) |
| `replacement` | Yes | New XML fragment; **The root element `id` will be automatically injected as `block_id`** by the CLI, and the user does not need to add it himself (if it has been added and it is inconsistent, it will be overwritten to the correct value) |

### action = `block_insert`

| Field | Required | Description |
|------|------|------|
| `action` | Yes | `"block_insert"` |
| `insertion` | is | the XML fragment to insert |
| `insert_before_block_id` | No | Insert before this block; if omitted (this field is not provided), append to the end of the page |

## Quick check on legal root elements

`block_replace.replacement` and `block_insert.insertion` must be rooted in a legal element defined by SML 2.0. For the complete authoritative definition, see [`slides_xml_schema_definition.xml`](slides_xml_schema_definition.xml); only types that can be used as **root** + the minimum workable fragment of each type are listed here.

| Elements | Purpose | Key Points |
|---|---|---|
| `<shape>` | All shapes such as rectangle/ellipse/triangle/text box | `type` is required; CLI will automatically inject it when `<content/>` is missing |
| `<line>` | Line | Requires `startX/startY/endX/endY` |
| `<polyline>` | Polyline | `points` is discarded by the server when read back (the geometry has been stored in the database) |
| `<img>` | Image | `src` must be the `file_token` returned by [`+media-upload`](lark-slides-media-upload.md), not a URL |
| `<icon>` | Icon | `iconType` is taken from the iconpark resource; the semantic icon is first retrieved with `scripts/iconpark_tool.py search` |
| `<table>` | Table | Replacement of the entire table will **rebuild the internal td id**, and the old td block_id will become invalid immediately |
| `<td>` | Cell partial replacement | Only `block_replace`, not `block_insert`; `block_id` must be the latest td id obtained by `slide.get` |
| `<chart>` | Chart (line/bar/column/pie/area/radar/combo) | Must be embedded `<chartPlotArea>` + `<chartData>` + `<dim1>/<dim2>/<chartField>` |
| `<whiteboard>` | Artboard (SVG or Mermaid) | Embed `<svg>` or `<mermaid>`; the structure returned by `slide.get` does not contain internal data, but the complete new XML can be directly written for `block_replace` coverage; see [`lark-slides-whiteboard.md`](lark-slides-whiteboard.md) |

**Not available as root element**:

- `<video>` / `<audio>` - SML 2.0 does not have these two native elements; `<undefined type="video|audio">` is a placeholder during export (it is used instead when the server encounters an unsupported type) and cannot be written. Any attempt to insert/replace will return 3350001.

### Minimal XML fragment (remember to escape `"` to `\"` when embedding JSON)

`<shape>` (text box; `type` can also optionally be `rect`/`ellipse`/`triangle`/`custom`, etc.):
```xml
<shape type="text" topLeftX="80" topLeftY="80" width="800" height="120">
<content textType="title"><p>Title</p></content>
</shape>
```

`<img>`：
```xml
<img src="{file_token}" topLeftX="600" topLeftY="20" width="80" height="80"/>
```

`<polyline>`：
```xml
<polyline topLeftX="10" topLeftY="10" width="100" height="50" points="0,0 50,50 100,0"/>
```

`<table>`（2×2）：
```xml
<table topLeftX="30" topLeftY="80">
  <colgroup><col span="2" width="110"/></colgroup>
  <tr><td><content><p>A</p></content></td><td><content><p>B</p></content></td></tr>
  <tr><td><content><p>C</p></content></td><td><content><p>D</p></content></td></tr>
</table>
```

`<td>` (`block_replace` cell; `block_id` must be the latest td id obtained by `slide.get`):
```xml
<td><content><p>New content</p></content></td>
```

`<chart>` (`type` changed to `bar`/`column`/`pie`/`area`/`radar`/`combo` to switch graphics):
```xml
<chart topLeftX="30" topLeftY="300" width="300" height="200">
  <chartPlotArea><chartPlot type="line"/></chartPlotArea>
  <chartData>
    <dim1><chartField name="x" valueType="string">Q1,Q2,Q3,Q4</chartField></dim1>
    <dim2><chartField name="Sales" valueType="number">10,20,15,30</chartField></dim2>
  </chartData>
</chart>
```

## Return value

```json
{
  "xml_presentation_id": "slidesXXXXXXXXXXXXXXXXXXXXXX",
  "slide_id": "pfG",
  "parts_count": 1,
  "revision_id": 102
}
```

| Field | Description |
|------|------|
| `xml_presentation_id` | The real token after parsing (the wiki URL will change after parsing) |
| `slide_id` | Consistent with the input parameter |
| `parts_count` | The number of parts submitted this time |
| `revision_id` | The new version number after success, used when doing optimistic locking next time |
| `failed_part_index` | Exists when some parts fail, pointing to which part failed |
| `failed_reason` | Text description of the failure reason |

The entire batch is treated as an atomic transaction: if any part fails, the entire batch will not take effect. The server will tell you which one it is through `failed_part_index` / `failed_reason`; correct it according to this position and resend.

## Usage process

### Add pictures to existing pages (typical scenario)

```bash
PID=xxx
SID=yyy

# 1) Upload pictures
TOKEN=$(lark-cli slides +media-upload --as user \
  --file ./pic.png --presentation "$PID" | jq -r '.data.file_token')

# 2) block_insert to the end of the page
lark-cli slides +replace-slide --as user \
  --presentation "$PID" --slide-id "$SID" \
  --parts "$(jq -n --arg token "$TOKEN" \
    '[{action:"block_insert",insertion:("<img src=\""+$token+"\" topLeftX=\"500\" topLeftY=\"100\" width=\"200\" height=\"150\"/>")}]')"
```

### Change title (block_replace)

```bash
# First take the original page XML and find the 3-digit short id of the title block (such as bUn)
lark-cli slides xml_presentation.slide get --as user \
  --params "{\"xml_presentation_id\":\"$PID\",\"slide_id\":\"$SID\"}"

# block_replace replaces the entire title block (id is automatically injected)
lark-cli slides +replace-slide --as user \
  --presentation "$PID" --slide-id "$SID" \
--parts '[{"action":"block_replace","block_id":"bUn","replacement":"<shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>New title</p></content></shape>"}]'
```

### Batch: change title + add decorative image at one time

`block_replace` and `block_insert` can be mixed in the same `--parts`, and the entire batch will be executed atomically.

```bash
lark-cli slides +replace-slide --as user \
  --presentation "$PID" --slide-id "$SID" \
  --parts '[
{"action":"block_replace","block_id":"bab","replacement":"<shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>New title</p></content></shape>"},
    {"action":"block_insert","insertion":"<img src=\"<file_token>\" topLeftX=\"700\" topLeftY=\"400\" width=\"180\" height=\"100\"/>"}
  ]'
```

### Optimistic locking

```bash
# Record revision_id when reading
REV=$(lark-cli slides xml_presentation.slide get --as user \
  --params "{\"xml_presentation_id\":\"$PID\",\"slide_id\":\"$SID\"}" \
  | jq '.data.revision_id')

# Pass --revision-id when writing; passing a non-existent version number (exceeding the current revision) returns 3350002
lark-cli slides +replace-slide --as user \
  --presentation "$PID" --slide-id "$SID" --revision-id "$REV" \
  --parts "$PARTS"
```

## Common mistakes

| Phenomenon | Cause | Countermeasures |
|------|------|------|
| 3350001 + hint "block_id not found" | `parts[i].block_id` does not exist in the current page | Re-try `slide.get` to get the latest XML, press the short ID inside and fill it in again |
| 3350002 not found | `--revision-id` passed a version number that does not exist (exceeds the current revision) | Use `-1` or use `slide.get` to get a valid `revision_id` |
| `--parts[i] action "str_replace" is not supported` | CLI does not expose `str_replace` | Rewrite replacement requirements into `block_replace` / `block_insert` |
| `--parts contains N items, exceeds maximum of 200` | Submit too many parts at one time | Split multiple calls |
| `--parts[i] (block_replace) requires non-empty block_id` / `replacement` | Field is missing | Complete by parts element structure |
| `<img>` does not display / displays broken images | `src` writes the external link URL | Replace with `file_token` obtained through [`+media-upload`](lark-slides-media-upload.md) |
| 3350001 | `replacement` is not a legal single root XML fragment, or `block_id` does not exist | CLI has automatically injected `id` and `<content/>`; if an error is still reported, try `slide.get` again to get the latest XML to confirm that `block_id` exists; check whether the XML structure is legal; whether the coordinates exceed 960×540 |
| 403 | Insufficient permissions | Requires `slides:presentation:update` or `slides:presentation:write_only`; wiki URL also requires `wiki:node:read` |

## Related commands

- [xml_presentation.slide get](lark-slides-xml-presentation-slide-get.md) — Read the original page to get `block_id` / `revision_id`
- [xml_presentation.slide replace](lark-slides-xml-presentation-slide-replace.md) — Low-level replace API reference
- [+media-upload](lark-slides-media-upload.md) — Upload pictures to get `file_token`
- [lark-slides-edit-workflows.md](lark-slides-edit-workflows.md) — Read-modify-write closed loop + decision tree

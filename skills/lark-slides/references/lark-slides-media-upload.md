
# slides +media-upload (upload local pictures to Feishu Slides)

> **Prerequisite:** Read [`../lark-shared/SKILL.md`](../../lark-shared/SKILL.md) first to understand authentication, global parameters and security rules.

Upload local images to the specified presentation's Drive media library and return `file_token`. **Use the returned token as the value of `<img src="...">` in slide XML to display the image.**

## Order

```bash
# Pass xml_presentation_id directly
lark-cli slides +media-upload --as user \
  --file ./pic.png \
  --presentation slidesXXXXXXXXXXXXXXXXXXXXXX

# You can also pass the slides URL
lark-cli slides +media-upload --as user \
  --file ./chart.png \
  --presentation "https://xxx.feishu.cn/slides/slidesXXXXXXXXXXXXXXXXXXXXXX"

# Pass the wiki URL (CLI automatically parses wiki.spaces.get_node into a real token and verifies obj_type=slides)
lark-cli slides +media-upload --as user \
  --file ./pic.png \
  --presentation "https://xxx.feishu.cn/wiki/wikcnXXXXXX"

# Preview (no actual upload)
lark-cli slides +media-upload --file ./pic.png --presentation $PRES_ID --dry-run
```

## Return value

```json
{
  "file_token": "boxcnXXXXXXXXXXXXXXXXXXXXXX",
  "file_name": "pic.png",
  "size": 12345,
  "presentation_id": "slidesXXXXXXXXXXXXXXXXXXXXXX"
}
```

- **`file_token`**: write it into `<img src="...">`
- **`file_name` / `size`**: Upload file meta information
- **`presentation_id`**: the real `xml_presentation_id` after parsing (the wiki URL will change after parsing)

## Parameters

| Parameters | Required | Description |
|------|------|------|
| `--file` | Yes | Local image path, **must be a relative path** within CWD (such as `./pic.png`). **Max 20 MB** (slides upload API does not support multipart upload) |
| `--presentation` | Yes | `xml_presentation_id`, `/slides/<token>` URL, or `/wiki/<token>` URL |

> [!IMPORTANT]
> **The path must be within CWD**: `--file /abs/path/x.png` or `--file ../up/x.png` will be rejected by the CLI (reporting `unsafe file path`). If the material is in another directory, `cd` it first and then execute it.

## Usage process

### Add a new page with pictures to an existing PPT

```bash
# 1) Upload pictures
TOKEN=$(lark-cli slides +media-upload --as user \
  --file ./pic.png \
  --presentation $PRES_ID | jq -r .data.file_token)

# 2) Use file_token to create a new page with pictures
lark-cli slides xml_presentation.slide create --as user \
  --params "{\"xml_presentation_id\":\"$PRES_ID\"}" \
  --data "{\"slide\":{\"content\":\"<slide xmlns=\\\"http://www.larkoffice.com/sml/2.0\\\"><data><img src=\\\"$TOKEN\\\" topLeftX=\\\"100\\\" topLeftY=\\\"100\\\" width=\\\"320\\\" height=\\\"180\\\"/></data></slide>\"}}"
```

### Create a new PPT with pictures (it is recommended to use the `@` placeholder of `+create --slides`, which is done in one step)

```bash
# No need to separate +media-upload, just write src="@<local path>"
lark-cli slides +create --as user --title "Graph test" --slides '[
  "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data><img src=\"@./pic.png\" topLeftX=\"100\" topLeftY=\"100\" width=\"320\" height=\"180\"/></data></slide>"
]'
```

See [+create documentation](lark-slides-create.md#local image path-placeholder) for details.

### Add pictures to existing pages with PPT

After getting the `file_token`, go to the `block_insert` of [`+replace-slide`](lark-slides-replace-slide.md). There is no need to move the original XML, change the `slide_id`, or disrupt the page order:

```bash
PRES_ID=xxx
SID=yyy # The page to add pictures to

# 1) Upload pictures and get file_token
TOKEN=$(lark-cli slides +media-upload --as user \
  --file ./pic.png --presentation $PRES_ID | jq -r '.data.file_token')

# 2) block_insert to the end of the page (or use insert_before_block_id to specify the insertion position)
lark-cli slides +replace-slide --as user \
  --presentation "$PRES_ID" --slide-id "$SID" \
  --parts "$(jq -n --arg token "$TOKEN" \
    '[{action:"block_insert",insertion:("<img src=\""+$token+"\" topLeftX=\"500\" topLeftY=\"100\" width=\"200\" height=\"150\"/>")}]')"
```

Things to note:

1. **`<img>` coordinates avoid existing elements** - read the existing elements first, bbox and select the blank area; if there is not enough space, use `block_replace` first to move/shrink the existing elements before placing the image
2. **`<img>`’s `width:height` aligns with the original image proportion** - if the proportion is inconsistent, it will be cropped, see [xml-schema-quick-ref.md](xml-schema-quick-ref.md) `<img>` description

## Working principle

`+media-upload` internally calls `POST /open-apis/drive/v1/medias/upload_all` (single upload, maximum 20 MB), fixed use:

- `parent_type=slide_file` (the only value accepted by the slides backend, verified by actual testing)
- `parent_node=<xml_presentation_id>`

**Don't try to use `slides_image`, `slide_image`, etc. parent_type** - the backend will return 1061001 / 1061002 errors. This is a special convention for slides.

## Common mistakes

| Error code | Meaning | Solution |
|--------|------|----------|
| 1061002 | params error / unsupported parent_type | Do not use the native API to spell parent_type yourself; use `+media-upload` |
| 1061004 | forbidden: The current identity does not have editing permissions for this presentation | Confirm that the current identity (user or bot) has editing permissions for the target PPT. Common reasons for bot mode: The PPT was not created by the bot - you can use `+create --as bot` to create a new one, or authorize the bot as a user `lark-cli drive permission.members create --as user...` |
| 1061044 | parent node not exist | The token given by `--presentation` is wrong or not of slides type |
| 403 | Insufficient permissions | Check `docs:document.media:upload` scope; wiki URL also requires `wiki:node:read` |

## Related commands

- [+create](lark-slides-create.md) — Create a new PPT (supports `@` placeholder to automatically upload images)
- [+replace-slide](lark-slides-replace-slide.md) — Add/replace images to existing pages (`block_insert` / `block_replace`)
- [xml_presentation.slide create](lark-slides-xml-presentation-slide-create.md) — Create a slide page (get the file_token and insert it into XML)

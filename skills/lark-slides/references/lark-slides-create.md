
# slides +create (Create Feishu slides)

> **Prerequisite:** Read [`../lark-shared/SKILL.md`](../../lark-shared/SKILL.md) first to understand authentication, global parameters and security rules.

Create a new Feishu slide presentation, optionally adding page content in one step.

## Order

```bash
#Create blank PPT
lark-cli slides +create --title "Project Report"

#Create PPT + add slide page
lark-cli slides +create --title "Project Report" --slides '[
"<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data><shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>Cover</p></content></shape></data></slide>",
"<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data><shape type=\"text\" topLeftX=\"80\" topLeftY=\"80\" width=\"800\" height=\"120\"><content textType=\"title\"><p>Second page</p></content></shape></data></slide>"
]'

#Create as application identity (automatically authorize the current user)
lark-cli slides +create --title "Project Report" --as bot

# Preview (do not execute)
lark-cli slides +create --title "Project Report" --slides '[...]' --dry-run
```

## Return value

After the tool executes successfully, it returns a JSON object containing the following fields:

- **`xml_presentation_id`** (string): The unique identifier of the presentation. This ID is required when adding pages later.
- **`title`** (string): presentation title
- **`url`** (string, optional): The online link of the presentation. If returned, it must be displayed to the user (requires drive related permissions; if the acquisition fails, this field will not be returned)
- **`revision_id`** (integer): presentation version number
- **`slide_ids`** (string[], optional): only returned when `--slides` is passed, the list of successfully added page IDs
- **`slides_added`** (integer, optional): only returned when `--slides` is passed, the number of pages successfully added
- **`images_uploaded`** (integer, optional): Returned only when `--slides` contains `@<local path>` placeholder, the number of uploaded images after deduplication
- **`permission_grant`** (object, optional): Returned only when `--as bot` is used, indicating whether the current CLI user has been automatically granted manageable permissions

> [!IMPORTANT]
> When `--slides` is not passed, `slides +create` only creates a blank presentation. After creation, you need to use `xml_presentation.slide create` to add slide content page by page.
>
> When `--slides` is passed, the CLI first creates a blank presentation, and then calls `xml_presentation.slide create` page by page to add pages. If a page fails to be added, the CLI will stop and report an error, and the created presentation and added pages will be retained.
>
> If the presentation was created as an application (bot), such as `lark-cli slides +create --as bot`, the CLI will try to automatically grant `full_access` (administrable permissions) to the presentation for the current CLI user.
>
> When created as an application, an additional `permission_grant` field will be returned in the result to clearly indicate the authorization result:
> - `status = granted`: The current CLI user has been granted manageable permissions for this presentation
> - `status = skipped`: There is no local `open_id` available for the current user, so there will be no automatic authorization
> - `status = failed`: The presentation was created successfully, but automatic authorization of the user failed
>
> **Do not perform owner transfers without authorization. ** If the user needs to transfer the owner to himself, he must confirm it separately.

## Parameters

| Parameters | Required | Description |
|------|------|------|
| `--title` | No | Presentation title (defaults to "Untitled" if not passed) |
| `--slides` | No | JSON array of slide content, each element is a `<slide>` XML string (up to 10; if there are more than 10 pages, please use `+create` to create a blank PPT first, and then use `xml_presentation.slide create` to add it page by page) |

## `--slides` parameter format

```json
[
"<slide xmlns=\"http://www.larkoffice.com/sml/2.0\">...Page 1 XML...</slide>",
"<slide xmlns=\"http://www.larkoffice.com/sml/2.0\">...Page 2 XML...</slide>"
]
```

JSON string array, each element is the complete XML of one page of slide. The CLI is internally responsible for packaging it into the `{"slide": {"content": "..."}}` format required by the API and calling it page by page.

### Local image: `@<path>` placeholder

If the `src` attribute of the `<img>` element starts with `@`, the CLI will treat it as a local file path, automatically upload it to the current presentation, and replace the placeholder with the returned `file_token`.

```bash
lark-cli slides +create --as user --title "Graph test" --slides '[
  "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data><img src=\"@./assets/chart.png\" topLeftX=\"100\" topLeftY=\"100\" width=\"320\" height=\"180\"/></data></slide>"
]'
```

Behavior:

- The path is resolved relative to the **current working directory** (CWD); **must be a relative path within CWD** (such as `./pic.png`, `./assets/x.png`)
- When the same picture is referenced multiple times, it will only be uploaded once (remove duplicates by path)
- `src` that does not start with `@` will be retained as it is, but **only allowed to write `file_token`** obtained by `slides +media-upload`; **It is forbidden to write http(s) external link URL**: Feishu slides rendering end will not proxy external link images, and external link src usually displays broken images. To use network images, you must first download them to CWD and then go through the upload process.
- The maximum size of a single image is 20 MB (slides upload API does not support multi-part upload)
- During the verification phase, the existence and size of all placeholder files will be checked; if a file is missing or exceeds the limit, an error will be reported directly, and a blank PPT placeholder will not be created.
- Create a blank PPT → Upload all images → Replace token → Create slides page by page, execute in this order

> [!IMPORTANT]
> **The path must be within CWD**: `@/abs/path/x.png` or `@../up/x.png` will be rejected by the CLI (reporting `unsafe file path`). If the material is in another directory, `cd` it first and then execute it.

### Add a new page with pictures to an existing PPT

`+create --slides` only uses the `@` placeholder when creating a new PPT. Adding a new page with pictures to an existing PPT requires two steps (CLI does not encapsulate this combination):

```bash
# 1) Upload pictures
TOKEN=$(lark-cli slides +media-upload --as user \
  --file ./pic.png --presentation $PRES_ID | jq -r .data.file_token)

# 2) Use the returned file_token to create a new page with images
lark-cli slides xml_presentation.slide create --as user \
  --params "{\"xml_presentation_id\":\"$PRES_ID\"}" \
  --data "{\"slide\":{\"content\":\"<slide xmlns=\\\"http://www.larkoffice.com/sml/2.0\\\"><data><img src=\\\"$TOKEN\\\" topLeftX=\\\"100\\\" topLeftY=\\\"100\\\" width=\\\"200\\\" height=\\\"200\\\"/></data></slide>\"}}"
```

## Create next steps

If `--slides` is not used, the `xml_presentation_id` returned by `slides +create` is used for subsequent operations:

```bash
# Step 1: Create a blank PPT
PRES_ID=$(lark-cli slides +create --title "Project Report" | jq -r '.data.xml_presentation_id')

# Step 2: Add page (using returned xml_presentation_id)
lark-cli slides xml_presentation.slide create --as user \
  --params "{\"xml_presentation_id\":\"$PRES_ID\"}" \
  --data '{
    "slide": {
      "content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\">...</slide>"
    }
  }'
```

## Common mistakes

| Error code | Meaning | Solution |
|--------|------|----------|
| 400 | Parameter error | Check whether the parameter format is correct |
| 403 | Insufficient permissions | Check if you have `slides:presentation:create` and `slides:presentation:write_only` scope |

## Related commands

- [xml_presentation.slide create](lark-slides-xml-presentation-slide-create.md) — Add slide page
- [xml_presentations get](lark-slides-xml-presentations-get.md) — Read PPT content

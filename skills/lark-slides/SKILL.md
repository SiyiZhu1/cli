---
name: lark-slides
version: 1.0.0
description: "Feishu Slides: Create and edit slides. Create presentations, read slide content, manage slide pages (create, delete, read, partial replacement). Used when the user needs to create or edit slides, read or modify a single page. When the user gives the /slides/ URL/token of doubao.com, this skill should also be used directly, and do not fall back to WebFetch because the domain name is not Feishu; routing is based on the URL path pattern and token, not the domain name. Not responsible: Cloud document content editing (go lark-doc), independent drawing board objects in cloud documents (use lark-whiteboard, note that the flow chart/architecture diagram embedded in slide still belongs to this skill), upload or download ordinary files (use lark-drive) "
metadata:
  requires:
    bins: ["lark-cli"]
  cliHelp: "lark-cli slides --help"
---

# slides (v1)

## Quick Reference

| User requirements | Priority actions | Key documents/commands |
|----------|----------|-----------------|
| Create a new PPT | Plan `slide_plan.json` first, then choose one or two steps to create according to complexity | `planning-layer.md`, `visual-planning.md`, `asset-planning.md`, `slides +create` |
| Existing PPT has been significantly rewritten | Use `+replace-pages` for multi-page full page reconstruction, and `+replace-slide` for single-page partial editing | `xml_presentations.get`, `lark-slides-replace-pages.md`, `lark-slides-edit-workflows.md` |
| Edit a single title, text block, image or partial element | Prioritize block-level replacement/insertion without changing page order | `slides +replace-slide`, `lark-slides-replace-slide.md` |
| Read or analyze existing PPT | Parse slides/wiki token, read back full text or single page XML, save `xml_presentation_id`, `slide_id`, `revision_id` | `xml_presentations.get`, `xml_presentation.slide.get` |
| Get a screenshot of the slide page | Specify the page with `slide_id` or page number | `slides +screenshot`, `lark-slides-screenshot.md` |
| Upload or use images | Upload as `file_token` first, prohibit direct writing of http(s) external links | `slides +media-upload`, or `@./path` placeholder of `+create --slides` |
| Draw column/bar/line/area/radar/pie and other charts with data series in slide | Use native `<chart>` element | `xml-schema-quick-ref.md` |
| Draw flow charts, sequence diagrams, architecture diagrams, scatter plots, funnel charts or decorative patterns in slides | You must first use the Read tool to read the reference document and then generate the `<whiteboard>` element | [`lark-slides-whiteboard.md`](references/lark-slides-whiteboard.md) |
| Use semantic icons | Search IconPark first, then write `<icon iconType="...">` | `iconpark_tool.py search → resolve`, `iconpark.md` |
| Creation failed, blank page, 3350001, layout exception | Read back the status first, and then fix according to the troubleshooting list, without assuming that the original operation is atomically successful | `troubleshooting.md`, `validation-checklist.md` |

**CRITICAL — Before starting, MUST use the Read tool to read [`../lark-shared/SKILL.md`](../lark-shared/SKILL.md). Authentication, permissions, and global parameters are governed by lark-shared.**

**CRITICAL — Before generating any XML, MUST read [xml-schema-quick-ref.md](references/xml-schema-quick-ref.md) using the Read tool. Do not guess the XML structure from memory.**

**CRITICAL — Hard constraints for PPT generation and template editing: the PPT size is 960x540; keep primary content within page bounds. Use generative images where possible and image search as support; presentations must combine visuals and text. Do not stack more than three shapes solely to mimic a concrete object. When generating a background image, explicitly request that it contains no text. When the user specifies a PPT template, use the lark-drive skill to import it as Lark Slides. Read it back to understand every page layout, then edit the existing presentation directly: update text and images, add or remove template pages as needed, and strictly preserve the original layout and fonts. Change content only; do not redesign. Read back and fine-tune the result, condensing text or reducing font size to eliminate overflow and adjusting shape order or placement to prevent text obstruction.**

**CRITICAL — When creating a new presentation or substantially rewriting a page, MUST generate `.lark-slides/plan/<deck-or-task-id>/slide_plan.json` before generating XML. Create the corresponding directory first. For planning-layer rules and intermediate-artifact lifecycle, see [planning-layer.md](references/planning-layer.md). Small edits to existing pages, such as replacing a title or inserting a block, are exempt.**

**CRITICAL — When creating a new presentation or substantially rewriting a page, MUST read [visual-planning.md](references/visual-planning.md) before generating XML to ensure that `layout_type`, `visual_focus`, and `text_density` actually change page geometry, the primary visual, and text volume.**

**CRITICAL — When creating a new presentation or substantially rewriting a page, `asset_need` planning MUST follow [asset-planning.md](references/asset-planning.md): plan metadata only, include `fallback_if_missing`, and do not require actual asset searches, downloads, or uploads.**

**CRITICAL — After creation or a substantial rewrite, MUST perform the explicit validation in [validation-checklist.md](references/validation-checklist.md): read back the complete XML; check page count, key elements, blank or broken pages, visible overflow, and layout risks. For static XML syntax and text-overlap checks, prefer [`scripts/xml_text_overlap_lint.py`](scripts/xml_text_overlap_lint.py).**

**CRITICAL — Before creation and during failure troubleshooting, MUST check XML escaping, structure, shell truncation, image tokens, 3350001, and layout risks according to [troubleshooting.md](references/troubleshooting.md).**

**Edit existing slide pages**: For single titles, text blocks, pictures or local elements, [`+replace-slide`](references/lark-slides-replace-slide.md) is preferred (block-level replacement/insertion, page order is unchanged); for multi-page changes to existing Slides, [`+replace-pages`](references/lark-slides-replace-pages.md) is preferred to rebuild pages in batches in the original presentation to avoid `slides +create` generates new links. See [`lark-slides-edit-workflows.md`](references/lark-slides-edit-workflows.md) for selecting actions and the complete read-modify-write process.

## Identity selection

Feishu slides are usually users' own content resources. **By default, you should explicitly use `--as user` (user identity) to perform slides related operations**, and always specify the identity explicitly.

- **`--as user` (recommended)**: Create, read, and manage presentations as the currently logged in user. Complete user authorization before execution:

```bash
lark-cli auth login --domain slides
```

- **`--as bot`**: Use only when the user explicitly requests to operate as the application, or when the bot needs to hold/create resources. When using a bot identity, additionally confirm whether the bot actually has access to the target presentation.

**Execution Rules**:

1. Create, read, add and delete slides, and continue editing existing PPT according to the link given by the user. By default, `--as user` is used first.
2. If insufficient permissions occur, first check whether the bot identity is being misused; do not fall back to bot by default.
3. Only switch to `--as bot` when the user explicitly requests "operate with application identity/bot identity", or the current workflow is for the bot to create resources and then perform collaborative authorization.

## Must be done before execution

> **Important**: `references/slides_xml_schema_definition.xml` is the only correct XML protocol source for this skill; the other mds are just summaries of it and the CLI schema.

High frequency read only:

- [xml-schema-quick-ref.md](references/xml-schema-quick-ref.md)
- [planning-layer.md](references/planning-layer.md) (new/substantially rewritten)
- [visual-planning.md](references/visual-planning.md) (new/substantially rewritten)
- [asset-planning.md](references/asset-planning.md) (new/substantially rewritten)
- [validation-checklist.md](references/validation-checklist.md) (created / significantly rewritten)

Read more as needed:

- Create: [`lark-slides-create.md`](references/lark-slides-create.md)
- Edit: [`lark-slides-edit-workflows.md`](references/lark-slides-edit-workflows.md), [`lark-slides-replace-slide.md`](references/lark-slides-replace-slide.md), [`lark-slides-replace-pages.md`](references/lark-slides-replace-pages.md)
- Screenshot: [`lark-slides-screenshot.md`](references/lark-slides-screenshot.md)
- Image: [`lark-slides-media-upload.md`](references/lark-slides-media-upload.md)
- Flow chart / sequence diagram / architecture diagram / decorative pattern: [`lark-slides-whiteboard.md`](references/lark-slides-whiteboard.md)
- Icon: [`iconpark.md`](references/iconpark.md), [`scripts/iconpark_tool.py`](scripts/iconpark_tool.py)
- Troubleshooting: [`troubleshooting.md`](references/troubleshooting.md)
- Full protocol: [`slides_xml_schema_definition.xml`](references/slides_xml_schema_definition.xml)

## Workflow

> **This is a presentation, not a document. ** Each slide is an independent visual picture, the information density should be low, and the layout should be left blank.

### Design Ideas

Don’t produce slides that don’t feel designed. Pure white background + title + bullets can only be used as a minimalist temporary draft and cannot be used as a formal delivery.

Before starting to write XML, first determine the deck-level visual strategy in `slide_plan.json`:

- **Themed color matching**: The color matching must serve the theme, industry and audience, and do not default to blue business style. If the same set of colors is changed to a completely different theme and it still works, it means that the color matching is not specific enough.
- **Primary to Secondary Ratio**: Choose 1 primary color to bear about 60-70% of the visual weight, 1-2 secondary colors to bear structure and zoning, and 1 accent color to be used only for key numbers, conclusions or action points. Don't make all colors equally weighted.
- **Background Consistency**: First determine the background strategy for the entire deck, and maintain the same light and dark tone and background color system by default; only sections, transitions, or emphasis pages can intentionally change the background, and the changes must be made to look like they belong to the same set of designs through the same main color, texture, sidebar, or motif. No matter how dark or light it is, make sure there is sufficient contrast between the text, icons, and lines.
- **Unified motif**: Choose a reusable visual motif throughout the text, such as thick sidebars, circular icon bottoms, half-bleed image areas, numbered nodes, character blocks in the upper left of cards, or large numbers. Don’t use a different set of decorative language on each page.

Each page should have at least one visual element: a picture, icon, chart, table, process, contrasting structure, large number, schematic, or abstract visual composed of shapes. The text box itself is not the main visual.

These page forms can be given priority:

- **Double column structure**: left text and right image or left image and right text, visual area accounts for 35-45% of the width.
- **Icon Row**: The icon is in a color block or circular bottom, with a short title and an explanation on the right.
- **2x2 / 2x3 grid**: suitable for capabilities, modules, risks, and action items, and the content of each grid remains at the same level.
- **Half-bleed vision**: Pictures or abstract shapes occupy the left/right half of the screen, and the text is covered or arranged on the edge.
- **Big Number Card**: Use 60-72pt numbers for key indicators, with 10-14pt labels underneath.
- **Contrast column**: before/after, plan A/B, problem/solution are placed side by side, and the title is strictly aligned with the baseline.
- **Timeline/Flowchart**: Steps are expressed using nodes and arrows, and the direction of the process must be visible at a glance.

Font and spacing recommendations:

- Title 36-44pt, key conclusions can be larger; text 14-18pt; notes 10-12pt.
- Text is left aligned by default; only use centering on the cover, at the end, or in large number scenes.
- Page margins should be at least 40px; keep 24-40px spacing between content blocks and be consistent within the same deck.
- Leave real space in the inner margins of the card, and do not let the text touch the edge; consider the text box padding when aligning the shape and text.

Common mistakes to avoid:

- Don’t reuse the same title + three bullets layout for all pages.
- Do not use low-contrast text or low-contrast icons, such as light gray text on a light background.
- Do not let decorative lines pass through the text, or let footers, sources, and numbers crowd out the main content.
- Don't represent missing material as a blank image frame; must press `fallback_if_missing` to generate XML-native visuals.
- Don’t leave placeholder copy, sample company names, sample dates, or content that is irrelevant to the user’s topic.

### Creation Method Selection

| Scenario | Recommended method |
|------|----------|
| Simple XML (1-3 pages, simple structure, almost no complex Chinese and special characters) | `slides +create --slides '[...]'' Create in one step |
| Complex XML (multiple pages, including Chinese, large text, complex layout, nested quotation marks, many special characters) | **Two-step creation**: First use `slides +create` to create a blank PPT, and then use `xml_presentation.slide create` to add it page by page |
| If there is an existing PPT, continue to append or insert the page | Use `xml_presentation.slide create`, and cooperate with `before_slide_id` if necessary |

> [!WARNING]
> The risk of `--slides '[...]'` is mainly in the shell parameter passing, rather than the simple page number. Even if there is only 1 page, as long as the XML is complex enough, it is recommended to use the two-step creation method.

> [!IMPORTANT]
> `slides +create --slides` The bottom layer will be created page by page, not an atomic operation. If it fails halfway, first record `xml_presentation_id`, read it back to confirm the current status, and then continue to repair or append.

```text
Step 1: Requirements clarification & knowledge acquisition
- Clarify topic, audience, number of pages, style
- Read xml-schema-quick-ref.md; when creating/rewriting significantly, also read planning-layer.md, visual-planning.md, asset-planning.md

Step 2: Generate outline → User confirmation → Write slide_plan.json
- Generate structured outline for user confirmation
- New / substantial rewrite must first create the directory and write it to `.lark-slides/plan/<deck-or-task-id>/slide_plan.json`
- plan fields, path naming and `asset_need` structure are implemented as per planning-layer.md / asset-planning.md

Step 3: Generate XML according to slide_plan.json → Create
- Page-by-page consumption plan: key_message determines the main conclusion, layout_type determines the geometry, visual_focus determines the main vision, text_density determines the amount of text
- When there is a lack of real material, you must use `fallback_if_missing` to generate XML-native cover-up vision; do not leave it blank
- The creation method is judged by "Creation method selection"; pictures, complex XML, escaping and 3350001 are checked by lark-slides-create.md, media-upload.md and troubleshooting.md.

Step 4: Review & Deliver
- After creation, you must use xml_presentations.get to read the full text XML, and make explicit verification records according to validation-checklist.md, including XML text overlap check
- Failure or partial success should be handled according to troubleshooting.md; local problems should be corrected with `+replace-slide` first
- No problem → Delivery: Tell the user the presentation ID and how to access it
```

### jq command template (used when editing existing PPT)

It is recommended to use `+create --slides` to create a new PPT. The following jq template is suitable for appending pages to existing presentations, which can avoid manual escaping of double quotes:

```bash
# Append to the end
lark-cli slides xml_presentation.slide create \
  --as user \
  --params '{"xml_presentation_id":"YOUR_ID"}' \
  --data "$(jq -n --arg content '<slide xmlns="http://www.larkoffice.com/sml/2.0">
  <style><fill><fillColor color="BACKGROUND_COLOR"/></fill></style>
  <data>
Place elements such as shape, line, table, chart, whiteboard, etc. here
  </data>
</slide>' '{slide:{content:$content}}')"

# Before inserting into the specified page: before_slide_id must be in --data body, at the same level as slide
# ⚠️ Do not write before_slide_id into --params - CLI will silently deliver unknown query parameters, the server will ignore them, and the new page will run to the end
lark-cli slides xml_presentation.slide create \
  --as user \
  --params '{"xml_presentation_id":"YOUR_ID"}' \
  --data "$(jq -n --arg content '<slide ...>...</slide>' --arg before 'TARGET_SLIDE_ID' \
    '{slide:{content:$content}, before_slide_id:$before}')"
```

> Gradient color must use `rgba()` format with percentage stops, such as `linear-gradient(135deg,rgba(15,23,42,1) 0%,rgba(56,97,140,1) 100%)`. Using `rgb()` or omitting a stop will cause the server to fall back to white.

### Outline template

Use the following format when generating the outline and hand it over to the user for confirmation:

```text
[PPT Title] — [Positioning Description] for [Target Audience]

Page structure (N pages):
1. Cover page: [Title copy]
2. [Page Topic]: [Point 1], [Point 2], [Point 3]
3. [Page Topic]: [Key Points Description]
...
N. Ending page: [Ending copy]

Style: [color scheme], [typography style]
```

## Core concepts

### URL format and Token

| URL format | Example | Token type | Processing method |
|----------|------|-----------|----------|
| `/slides/` | `https://example.larkoffice.com/slides/xxxxxxxxxxxxx` | `xml_presentation_id` | The token in the URL path is used directly as `xml_presentation_id` |
| `/wiki/` | `https://example.larkoffice.com/wiki/wikcnxxxxxxxxx` | `wiki_token` | ⚠️ **Cannot be used directly**, you need to query to get the real `obj_token` |

> `+replace-slide` and `+media-upload` shortcuts will automatically parse the above two URLs; when calling the native API directly, you still need to manually parse the wiki link.

### Special handling of Wiki links (key!)

The knowledge base link (`/wiki/TOKEN`) cannot be directly used as `xml_presentation_id`. Before calling the native API directly, first query the wiki node, confirm that `node.obj_type == "slides"`, and then use `node.obj_token` as the real presentation ID.

```bash
lark-cli wiki spaces get_node --as user --params '{"token":"wiki_token"}'
```

Shortcut `+replace-slide` and `+media-upload` will automatically parse the `/wiki/` URL; you only need to do this step yourself when calling `xml_presentations.*` / `xml_presentation.slide.*` manually.

### Resource relationship

```text
Wiki Space (Knowledge Space)
└── Wiki Node (knowledge base node, obj_type: slides)
    └── obj_token → xml_presentation_id

Slides
├── xml_presentation_id (unique identification of presentation)
├── revision_id (version number)
└── Slide (slide page)
└── slide_id (unique identifier of the page)
```

## Shortcuts and API

Shortcut is a high-level encapsulation of common operations (`lark-cli slides +<verb> [flags]`). Operations with Shortcut are preferred.

| Shortcut | Description |
|----------|------|
| [`+create`](references/lark-slides-create.md) | Create PPT (optional `--slides` to add pages in one step, support `<img src="@./local.png">` placeholder automatic upload) |
| [`+media-upload`](references/lark-slides-media-upload.md) | Upload local images to the specified presentation, return `file_token` (used as `<img src="...">`), maximum 20 MB |
| [`+replace-slide`](references/lark-slides-replace-slide.md) | Block-level replacement/insertion (`block_replace` / `block_insert`) of existing slide pages, automatically injecting id and `<content/>` without changing the page order |
| [`+replace-pages`](references/lark-slides-replace-pages.md) | Rebuild multiple pages in batches in the original presentation: first create a new page in front of the old page, and then delete the old page; suitable for multi-page changes to existing Slides, without creating new links |

Use native API without Shortcut override. High-frequency resources: `xml_presentations.get` reads the full text; `xml_presentation.slide.create/delete/get/replace` manages a single page.

```bash
lark-cli schema slides.<resource>.<method> # You must check the parameter structure before calling the API
lark-cli slides <resource> <method> [flags] # Call API
```

> **Important**: When using the native API, you must first run `schema` to view the `--data` / `--params` parameter structure, and do not guess the field format.

## Core Rules

1. **Plan first and then write XML**: When creating a new presentation or substantially rewriting the page, you must first write `.lark-slides/plan/<deck-or-task-id>/slide_plan.json`; style and outline can only be used as planning input and cannot bypass the planning layer.
2. **Creation process**: Simple short XML (1-3 pages, simple structure, few special characters) can be created in one step with `slides +create --slides '[...]'`; if the content is complex, contains pictures/large sections of Chinese text/nested quotes/more special characters, or exceeds 10 pages, the default is to use `slides +create` to create a blank PPT first, and then use `xml_presentation.slide.create` to add it page by page.
3. The direct child elements of **`<slide>` are only `<style>`, `<data>`, and `<note>`**: text and graphics must be placed within `<data>`
4. **Text is expressed through `<content>`**: `<content><p>...</p></content>` must be used, text cannot be written directly in shape
5. **Save key ID**: Subsequent operations require `xml_presentation_id`, `slide_id`, `revision_id`
6. **Delete with caution**: The deletion operation is irreversible and at least one slide should be retained.
7. **Edit existing pages and update the original link first**: Use `+replace-slide` (`block_replace` / `block_insert`) to modify a single shape/img, do not rebuild the whole page; use `+replace-pages` to rebuild multiple whole pages of existing Slides, do not use `slides +create` to create a new entire PPT; only manual `slide.create` + is used for special single-page whole-page operations without shortcut coverage. `slide.delete`
8. **`<img src>` can only use the `file_token` uploaded to Feishu drive, and the use of http(s) external link URLs is prohibited**: Feishu slides rendering end will not proxy external link images, and external link src is usually not displayed or broken in PPT. The process must be "First save the image locally → use `slides +media-upload` to upload or `+create --slides`'s `@./path` placeholder to automatically upload → take `file_token` and write it into `<img src>`". If the user provides a link to the network image, first `curl`/download it into CWD and then go through the upload process. Do not directly insert the external link URL into `src`. **The maximum image size is 20 MB** (slides upload API does not support multi-part upload).

> **Note**: If the md content is inconsistent with `slides_xml_schema_definition.xml` or `lark-cli schema slides.<resource>.<method>` output, the latter two shall prevail.

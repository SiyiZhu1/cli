# slides +screenshot

## Purpose

Get a screenshot of the slideshow page and save it as a local image file. By default, it is used for screenshots of existing PPT pages; when passing `--content`, it is used to directly render a single `<slide>` XML fragment preview. This shortcut will decode and write to the file in the CLI process. stdout only returns meta information such as file path, size, page ID, etc. to avoid outputting the image Base64 to the model.

Note: This screenshot capability is restricted by the application whitelist and is not available for most applications. When the screenshot fails, do not guide the user to apply for the `slides:presentation:screenshot` permission; after logging the error, downgrade to non-screenshot checking paths such as XML readback, structure lint, text overlap check, etc.

## Order

```bash
lark-cli slides +screenshot --as user \
--presentation '<xml_presentation_id or slides/wiki URL>' \
  --slide-number 1
```

Render local XML content:

```bash
lark-cli slides +screenshot --as user \
  --content @slide.xml
```

## Parameters

| Parameters | Required | Description |
|------|------|------|
| `--presentation` | list pattern required | `xml_presentation_id`, `/slides/` URL, or `/wiki/` URL which parses to slides. Cannot be used when passing `--content` |
| `--slide-id` | The list mode provides at least one of `--slide-id` / `--slide-number` | Page short ID; repeated when taking screenshots of multiple pages |
| `--slide-number` | The list mode provides at least one of `--slide-id` / `--slide-number` | Page number; repeated when taking screenshots of multiple pages |
| `--content` | Required for render mode | `<slide>` XML fragment to be rendered directly; supports direct value passing, `@file`, `-` stdin. After passing in, you cannot pass in `--slide-id` / `--slide-number` at the same time |
| `--output-dir` | No | Output directory, default `.lark-slides/screenshots`; must be a relative path within the current directory |
| `--output-name` | No | The output file name stem of render mode; if not specified, the returned `slide_id` will be used first, otherwise `rendered-slide` will be used. If the target file already exists, an incremental suffix will be automatically appended to avoid overwriting |

## Example

### Single page screenshot

```bash
lark-cli slides +screenshot --as user \
  --presentation slides_example_presentation_id \
  --slide-number 1
```

### Multi-page screenshots

```bash
lark-cli slides +screenshot --as user \
  --presentation slides_example_presentation_id \
  --slide-number 1 \
  --slide-number 2 \
  --output-dir .lark-slides/screenshots/demo
```

### Render XML preview

```bash
lark-cli slides +screenshot --as user \
  --content @.lark-slides/out/demo/slide.xml \
  --output-name preview
```

## Return value

Return JSON without Base64 image content:

```json
{
  "code": 0,
  "data": {
    "xml_presentation_id": "slides_example_presentation_id",
    "output_dir": ".lark-slides/screenshots",
    "screenshots": [
      {
        "slide_id": "slide_example_id",
        "slide_number": 1,
        "format": "png",
        "path": "/abs/path/.lark-slides/screenshots/slides_example_presentation_id_p001_slide_example_id.png",
        "size": 12345
      }
    ]
  },
  "msg": "success"
}
```

## Notes

1. Prioritize using `slides +screenshot` to save local images instead of Base64 the images to stdout.
2. When there is a PPT page screenshot, do not pass `--content`, use `--presentation` + `--slide-id` or `--slide-number`.
3. When previewing local XML, pass `--content @file` or `--content -`, and the content should be a single `<slide>` XML fragment; do not pass `--presentation` / `--slide-id` / `--slide-number` at this time.
4. `slide_id` is the page short ID, please use `--slide-number` for the page number.
5. The default file name in list mode contains presentation ID, page number and/or slide ID; when the file already exists, suffixes such as `_2` and `_3` are automatically appended to avoid overwriting old screenshots.
6. Screenshots come from server-side rendering results and are suitable for verifying whether the page is blank, broken, or has an obviously abnormal layout after creation/replacement.

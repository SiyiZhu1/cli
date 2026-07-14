# slides +replace-pages (multi-page full page reconstruction)

Batch replace multiple pages in existing presentations, keeping the original `xml_presentation_id` and original Slides links unchanged. Suitable for multi-page layout changes, coordinate rearrangement, and full-page visual reconstruction; partial editing of a single text box, picture, or shape is still preferred with [`+replace-slide`](lark-slides-replace-slide.md).

> Important: This is a multi-step orchestration, not a backend atomic transaction. The CLI performs "first create a new page before the old page, and then delete the old page" for each page; the old page will be retained if the creation fails. When deletion fails, old and new pages may exist at the same time, and you need to continue processing according to the returned results.

## Order

```bash
lark-cli slides +replace-pages \
  --as user \
  --presentation <slides_url_or_xml_presentation_id> \
  --pages @pages.json
```

## Parameters

| Parameters | Required | Description |
|------|------|------|
| `--presentation` | Yes | `xml_presentation_id`, `/slides/` URL or `/wiki/` URL |
| `--pages` | Yes | JSON array, each item contains `slide_id` and `content`; supports literal, `@file`, stdin `-` |
| `--dry-run` | No | Based on `slide_id` input and output replacement plan, do not execute create/delete |
| `--continue-on-error` | No | Stop on failure by default; when enabled, continue processing subsequent pages and mark failed items in the results |
| `--validate-only` | No | Only validate input and generate replacement plan, do not execute Slides get/create/delete |

## pages.json

```json
[
  {
    "slide_id": "slide_short_id_1",
    "content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data></data></slide>"
  },
  {
    "slide_id": "slide_short_id_2",
    "content": "<slide xmlns=\"http://www.larkoffice.com/sml/2.0\"><data></data></slide>"
  }
]
```

rule:

- `slide_id` must be provided for each item; `slide_number` is not supported.
- `content` must be full `<slide>...</slide>` XML.
- `slide_id` cannot be repeated in the same batch.
- The CLI will not read back the entire presentation; if `slide_id` is invalid, the create/delete phase will return corresponding errors.

## Dry Run

```bash
lark-cli slides +replace-pages --as user \
  --presentation "$PID" \
  --pages @pages.json \
  --dry-run
```

The output contains `xml_presentation_id`, `pages_count`, `plan`, as well as `old_slide_id`, `insert_before_slide_id` and action `create_before_then_delete_old` for each page. Dry-run only constructs a plan based on the input `slide_id` and does not call `xml_presentations.get` nor perform create/delete.

## Successful output

```json
{
  "xml_presentation_id": "xxx",
  "pages_count": 2,
  "status": "completed",
  "summary": {
    "replaced": 2,
    "failed": 0,
    "total": 2
  },
  "results": [
    {
      "old_slide_id": "old3",
      "new_slide_id": "new3",
      "status": "replaced"
    }
  ],
  "revision_id": 123
}
```

If `--continue-on-error` is used and any page fails, the CLI continues processing subsequent pages but eventually exits with a non-zero partial failure; stdout remains intact with `results`, top-level `ok` is `false`, and `status` is `partial_failure`.

`status` may be:

- `replaced`: The new page is created successfully and the old page is deleted successfully.
- `create_failed`: The creation of the new page failed, and the old page is retained.
- `delete_failed`: The new page has been created, but the deletion of the old page failed.

## Usage suggestions

1. Before major rewriting, use `xml_presentations.get` to save the current XML and record the `slide_id` of the page to be replaced.
2. Generate `pages.json` containing only `slide_id` and then run `--dry-run` or `--validate-only`.
3. Do not enable `--continue-on-error` by default unless it is acceptable that some pages have been replaced.
4. After replacement, read back the full-text XML and check the screenshot to confirm that the page order, visuals and text are not damaged.

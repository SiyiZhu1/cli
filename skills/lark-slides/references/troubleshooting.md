# Troubleshooting

This document covers common pre-creation self-tests, XML troubleshooting, and common failure handling for lark-slides. For command-specific issues, please refer to the corresponding reference first, such as `+replace-slide`, `+media-upload`, `xml_presentation.slide.create`.

## XML Preflight

Before actually creating or replacing, at least check:

- Special characters have been escaped: `&`, `<`, `>` in the text and title cannot be written naked; naked `&` in attribute values ​​must also be written as `&`.
- Attribute quote safety: XML attributes, shell quotes, and JSON string wrappers do not interrupt each other.
- The structure is legal: `<slide>` contains only `<style>`, `<data>`, and `<note>`, and the text is all within `<content>`.
- The image path is correct: `<img src="@...">` is only used in the support link of `+create --slides`; directly calling `xml_presentation.slide.create` must first obtain `file_token`.

## Failure Order

When encountering `invalid param`, a certain page creation failure, the page is blank or the layout is disordered, handle it in order:

1. Record the `xml_presentation_id`, do not assume that failure means nothing was created.
2. Use `xml_presentations.get` to read back and confirm whether some pages have been written.
3. Check whether the failed page contains unescaped characters: `Q&A -> Q&A`, the text `<` / `>` is written as `<` / `>`, and the attribute URL `a=1&b=2 -> a=1&b=2`.
4. Check for tag closures, attribute quotes, `<content>` structures, and `<slide>` direct child elements.
5. When the page is blank, overflows, overlaps, or goes out of bounds, press [validation-checklist.md](validation-checklist.md) to run the XML text overlap check, and manually check for visual risks such as out-of-bounds, truncation, and image and text overlapping; the tool currently only reports `xml_not_well_formed` / `bbox_overlap`.
6. If you use `--slides '[...]'`, if you suspect shell truncation, you will directly switch to two-step creation: first `slides +create`, and then use `xml_presentation.slide.create` to add page by page.
7. Use `+replace-slide` to correct local problems at the block level; when the entire page structure needs to be changed, use `slide.delete` for the old page + `slide.create` for the new page.

## Symptom Fixes

| Problems seen | How to deal with them |
|-----------|----------|
| The text is cut off/cannot be read in full | Increase the `width` or `height` of the shape, or reduce the amount of text |
| Elements overlap | Adjust `topLeftX` / `topLeftY` to increase the spacing |
| A large area of ​​the page is blank | Read back to confirm whether the content is written; if the content exists, reduce the spacing or add main elements |
| Text and background colors are too close | Use light text on a dark background and dark text on a light background |
| The table column width is unreasonable | Adjust the `width` value of `col` in `colgroup` |
| The chart is not displayed | Check whether `chartPlotArea` and `chartData` are both included, and whether the number of data in `dim1` / `dim2` matches |
| Part of the image is cropped | `width` / `height` of `<img>` is the size after cropping; if you want to display the whole image, let `width:height` align with the proportion of the original image |
| The image is not displayed / `<img src>` is still `@path` | `@` placeholder is only replaced in `+create --slides`; directly calling `xml_presentation.slide.create` must first use `+media-upload` to get `file_token` |
| The newly inserted `<img>` blocks the original elements | `slide.get` reads the original page and selects a blank position based on the existing block coordinates; if there is not enough space, move/shrink the existing blocks in the same batch of `--parts` and then illustrate |
| Gradient background turns white | Gradient must use `rgba()` format + percentage stop, such as `linear-gradient(135deg,rgba(30,60,114,1) 0%,rgba(59,130,246,1) 100%)` |
| The overall style is not unified | The cover page and the end page use the same background, and the content page maintains a consistent color scheme and font size system |

## Common Errors

| Error code/signal | Meaning | Solution |
|--------------|------|----------|
| 400 XML format error | XML syntax error | Check tag closing, attribute quotes, special character escaping |
| 400 Request packaging error | `--data` is not wrapped according to schema | Check whether `xml_presentation.content` or `slide.content` is passed in |
| The creation is successful but the page is blank / the content is missing / the layout is disordered | Common shell escaping or long parameter passing problems with `--slides '[...]'` | Use two-step creation instead, and read XML validation immediately after creation |
| 403 Insufficient permissions | Identity or scope mismatch | First check whether the bot identity has been misused, and then confirm scope and document permissions |
| 404 Presentation does not exist | `xml_presentation_id` is incorrect or does not have permission | Check token; wiki URL needs to resolve the real `obj_token` first |
| 404 Slide does not exist | `slide_id` is incorrect | Reread the presentation or slide and confirm the latest ID |
| 400 Unable to delete unique slide | Keep at least one page in the presentation | Create new page first, then delete old page |
| 1061002 Media upload params error | slides media upload parameters do not comply with the convention | Use `slides +media-upload`, do not spell the native `medias/upload_all`; the only available `parent_type` of slides is `slide_file` |
| 1061004 forbidden | The current identity does not have editing permissions for the presentation | Confirm that user/bot has editing permissions for the target PPT; bots are common in PPT and were not created by this bot |
| 3350001 | XML is not well-formed, XML structure does not meet server requirements, or replace fragment problem | Check unescaped characters first; look at `block_id` and `<content/>` in replace scenario |
| 3350002 | `revision_id` is greater than the current version | Use `-1` to get the current version, or re-read `xml_presentations.get` to get the latest `revision_id` |
| validation: unsafe file path | `--file` gives an absolute path or an upper-level path | `--file` must be a relative path within CWD; first `cd` to the material directory and then execute |

## Command-Specific References

- Image upload, `@path` placeholder, `file_token`: see [lark-slides-media-upload.md](lark-slides-media-upload.md) and [lark-slides-create.md](lark-slides-create.md).
- Block-level replacement, `block_id`, 3350001 replace details: see [lark-slides-replace-slide.md](lark-slides-replace-slide.md).
- Native `slide.create` wrapper, `before_slide_id` and jq template: see [lark-slides-xml-presentation-slide-create.md](lark-slides-xml-presentation-slide-create.md).

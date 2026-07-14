# Validation Checklist

After you create or significantly rewrite a presentation, you must do an explicit validation. The goal is to detect blank pages, XML corruption, content truncation, obvious overflow, weak visual hierarchy, and unvalidated output.

Small existing page editors also need to verify the corresponding scope: at least read the changed page or full-text XML to confirm that the target element has been updated and the surrounding structure has not been destroyed.

## Required Flow

1. Record the `xml_presentation_id` returned by create or edit, and the known `slide_id` / `revision_id`.
2. Use `xml_presentations.get` to read back the full XML.
3. Check whether the actual number of pages meets the plan or user requirements.
4. Check whether the expected main elements are present within `<data>` of each page.
5. Check that there are no obvious blank pages, damaged pages, missing titles, or missing key visuals.
6. Check that the page is not reduced to the title plus bullet list.
7. Check the visual hierarchy: the title, main visual, and supporting information can be distinguished.
8. Check for obvious overflow and layout risks: overlap, out-of-bounds, bottom crowding, long text boxes.
9. Provide a brief verification record in the final response.

Read back command:

```bash
lark-cli slides xml_presentations get --as user \
  --params '{"xml_presentation_id":"YOUR_ID"}'
```

## Automated XML Text Overlap Lint

After reading back the XML and saving it to a local file, run XML syntax and text overlap static checks first:

```bash
python3 skills/lark-slides/scripts/xml_text_overlap_lint.py --input <presentation.xml>
```

Passing standards:

- `summary.error_count == 0`. Any errors must be fixed before delivery.
- The current tool only checks for significant overlap between XML well-formed and text elements; it does not check for out-of-bounds, insufficient text height, graphic overlay, table/chart overlay, or bottom crowding.
- This tool is not a substitute for page count verification, key content verification, or true visual acceptance.

Common code processing directions:

| code | meaning | processing method |
|------|------|----------|
| `xml_not_well_formed` | XML syntax error or text not escaped | Fix tag closing, attribute quotes, `&` / `<` / `>` escaping |
| `bbox_overlap` | The estimated drawing area of ​​text elements obviously overlaps | Spread the text coordinates, reduce the text box/font size, or change to a clear column/grouping structure |

## Page Count And Structure

- The actual number of pages must equal the user request or the number of pages in `slide_plan.json`.
- If the creation process partially fails, first record the created `xml_presentation_id`, and then read back to confirm which pages have been written.
- Every page should contain `<data>` with at least one non-background body element within `<data>`.
- Cover pages, chapter pages, and summary pages can have less text, but cannot have empty backgrounds.
- Technical explanation pages, comparison pages, process pages, and architecture pages must have matching structural elements, such as group boxes, connections, timelines, tables, or graphical areas.

## Expected Elements

Check page by page according to `slide_plan.json` and user requirements:

- The title or main conclusion exists and can correspond to `key_message`.
- The main structure corresponding to `layout_type` has been generated.
- `visual_focus` is one of the most prominent or largest areas of information on a page.
- `text_density` affects the amount of text and does not replace planning with long bullet boxes.
- `asset_need` has been placed in the correct area when there is real material; when there is no real material, `fallback_if_missing` has been covered by XML shapes, lines, labels, tables or charts.

If the user specifies key pages, such as "Architecture Explanation", "Self-Attention Mechanism Explanation", "Comparison or Evolution Perspective", and "Summary Page", the final verification record must itemize that these pages exist.

## Blank Or Broken Page Signals

Consider the following situations as requiring repair before delivery:

- `<data/>` is empty, or only has background, decorative lines, or empty `<content/>`.
- Key text does not appear in readback XML.
- The image is still `@./path`, or `<img src>` is an http(s) external link.
- The picture area that the page depends on is empty and there is no fallback visual.
- The returned XML page is missing, the page order is obviously wrong, or the content of a page is truncated by the shell.
- A large number of shape coordinates are exactly the same, causing the main content to overlap.
- Gradient backgrounds fall back to blank or white, making text unreadable.

## Whiteboard Elements

When `slide.get` reads back XML, `<whiteboard>` blocks only return position attributes (`topLeftX`, `topLeftY`, `width`, `height`), SVG/Mermaid content is not returned with the XML.

- whiteboard verification can only check whether the coordinates are out of bounds: `topLeftX + width ≤ 960`, `topLeftY + height ≤ 540`.
- The correctness of SVG and Mermaid content cannot be verified by reading back the XML and requires human visual acceptance.
- Do not claim whiteboard content as verified in verification records unless the user confirms the visual.

## Layout And Overflow Risk

Prioritize fixing these obvious risks:

- The text or label box is not tall enough and the text is likely to be truncated.
- Multiple subject elements overlap in the same area, rather than intentionally overlapping the background.
- Important content crosses the canvas border, or is closer to the bottom than `y=500`.
- High-density pages use a single long bullet list with no columns, tables, or groupings.
- The difference in font size and color between the title, main visual, and text is too weak, and the visual hierarchy is unclear.
- All content pages have the same set of titles plus bullets coordinates.

## Verification Record

The final response must contain a brief verification record, in the recommended format:

```text
Verification record:
- Readback: xml_presentations.get executed, actual pages N / expected N.
- Key pages: Architecture explanation/Self-Attention/Comparison or evolution/Summary page all exist.
- Structure: Checked the main shape/img/table/chart elements, no obvious blank or broken pages.
- Layout: Checked title hierarchy, main visual, overlap/cross-border/text overflow risks.
```

Do not claim to have completed manual visual acceptance unless the visualization results are actually opened or obtained. The conclusion drawn from XML static inspection alone should be stated as "static inspection found no obvious problems".

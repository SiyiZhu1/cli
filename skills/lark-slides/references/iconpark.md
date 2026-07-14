#IconPark icon

IconPark icons are written into slides XML through `<icon>`, and `iconType` must come from the offline index or verified template of this skill to avoid spelling the path from memory.

## Machine priority process

```bash
python3 skills/lark-slides/scripts/iconpark_tool.py search --query "Growth Trend" --limit 8
python3 skills/lark-slides/scripts/iconpark_tool.py resolve --name chart-line
python3 skills/lark-slides/scripts/iconpark_tool.py list-categories
```

`search` returns a JSON array, each item contains `iconType`, `category`, `name`, `tags`, `score`. Directly write the selected `iconType` to XML and specify the visible color for the icon:

```xml
<icon iconType="iconpark/Charts/chart-line.svg" topLeftX="80" topLeftY="120" width="32" height="32">
  <fill>
    <fillColor color="rgba(37, 99, 235, 1)"/>
  </fill>
</icon>
```

## Usage rules

- Search first by default: For semantic icon requirements, you must first use `iconpark_tool.py search --limit 8` or `--limit 10`, so that the agent can make a secondary judgment based on the layout semantics from the candidates; do not read the full-text index, and do not make up non-existent `iconType`.
- Icons are used for concept cues, steps, states, indicators, roles and navigation; do not fill the layout with irrelevant decorative icons.
- Commonly used sizes: inline status icons 16-24px, card title icons 28-40px, main visual icons 56-96px.
- The icon must explicitly specify the color and have sufficient contrast with the background; dark backgrounds should be placed on light round/square bases first, or use `rgba(255, 255, 255, 1)` as the icon fill color.
- When a suitable icon cannot be found, use shape, line, and text to draw the XML-native fallback without leaving an empty icon position.

## High frequency example

| Semantics | iconType |
|---|---|
| Settings/Configuration | `iconpark/Base/setting.svg` |
| target | `iconpark/Base/aiming.svg` |
| Growing Trends | `iconpark/Charts/positive-dynamics.svg` |
| Polyline trend | `iconpark/Charts/chart-line.svg` |
| Proportion | `iconpark/Charts/chart-proportion.svg` |
| Data dashboard | `iconpark/Charts/data-screen.svg` |
| Success | `iconpark/Character/check-one.svg` |
| Failure/Risk | `iconpark/Character/close-one.svg` |
| Team/Users | `iconpark/Peoples/peoples.svg` |
| Security protection | `iconpark/Safe/protect.svg` |
| Global/Market | `iconpark/Travel/world.svg` |
| Email/Contact | `iconpark/Office/envelope-one.svg` |

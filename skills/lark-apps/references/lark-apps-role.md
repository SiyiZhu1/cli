# apps role 命令族 SOP

本页只处理妙搭应用内 RBAC 角色资源：角色查询与维护、角色成员维护、查询某个用户当前命中的角色。参数、必填项和示例以运行时 `lark-cli apps +<cmd> --help` 为事实源；本页只保留 Agent 容易误判的领域规则。

## 执行前速查：五条硬门槛

> [!CAUTION]
> 角色名称永远不能直接当作 `role_id`。错误：`+role-get --role-id role_001`；正确：先 `+role-list --name 'role_001'`，仅在 `data.total=1` 时取唯一 `data.items[0].role_id`，再调用 `+role-get`。不要先试错，也不要改成拉全量列表人工挑选。

> [!CAUTION]
> “删除角色 X”只是操作请求，不是不可逆删除确认。先读取准确角色和完整成员范围，明确告知 app、role、成员影响并请求确认；只有用户原话已经包含“确认不可逆删除”或在看到影响后明确确认，才允许执行 `+role-delete --yes`。

> [!CAUTION]
> 用户指定 CLI `table` 时，整个会话只保留一次 `--format table` 的原生 stdout。工具结果已展示 table 后，后续助手消息只说“查询完成，结果见上方 CLI 原生 table 输出”，不要再复制表头或数据行；只有工具结果未展示 stdout 时才转发一次。不要手工拼 Markdown 表或文字版副本，即使字段和值完全相同也不行。

> [!CAUTION]
> 用户只给部门名称时，固定执行下面的精确搜索；不要改用按未知 ID 反查，也不要搜索失败后用“角色里唯一的部门”推断目标：
>
> ```bash
> lark-cli api POST /open-apis/contact/v3/departments/search \
>   --params '{"user_id_type":"open_id","department_id_type":"open_department_id","page_size":50}' \
>   --data '{"query":"<部门名称>"}' --as user --format json
> ```
>
> 该接口的成功响应可能只返回 `open_department_id`，不保证有 `name`。必须原样传入用户给出的完整名称、拉完全部页，并且只接受恰好一个不同的 `od-...`；若条目带 `name`，还必须与输入完全相等。这个结论只能表述为“该完整 query 的唯一搜索结果”，不能伪称服务端返回并核对了名称。0 条、多条、未拉完分页、缺 scope、空响应或缺 ID 都必须停止写入；不要为了补 `name` 自动扩大 scope 或调用部门详情接口。

> [!CAUTION]
> 添加多类型成员时，先把所有用户、部门、群名称逐个解析完。总数不超过 100 时，再执行**一次** `+role-member-add`，按 `--users` / `--departments` / `--chats` 分桶传入真实 open ID。任一对象未解析时不要部分写入；总数超过 100 时在任何写入前停止，CLI 不会自动拆批，也不要把中文名或租户数字 ID 直接传给成员 flags。

不处理：

- 发布态链接谁能打开：用 `+access-scope-get` / `+access-scope-set`。
- 本地源码里的接口鉴权、`CanRole` / `@CanRole` / `<Can>` / `@Can` 落代码：不使用 lark-cli 内置编排；执行 `apps init` 后，只按应用工作区初始化出的项目内 skill 实现。
- 应用协作者、开发权限、自动化配置：去妙搭 Web。

切换到 access-scope 流程后仍要保留清晰的证据链：严格串行执行「角色/成员基线 → get → set → get → 角色/成员复核」。set 返回错误时也必须再次 get，证明最终状态；`3340002` 表示应用未发布，应报告环境阻塞，不能把失败说成成功，也不能未经用户另行确认就发布应用。整个流程不得调用任何 `role-*` 写命令。

## 先确认上下文

1. 用户给了 `app_...` 或妙搭链接：直接提取 `app_id`。
2. 用户只给应用名：先用 `apps +list` 定位；多候选让用户确认。
3. 当前目录是本地妙搭工程：优先读 `.spark/meta.json` 里的 `app_id`。
4. 用户是在“给功能加权限 / 写鉴权代码”：本页只负责平台角色资源；代码编排以 `apps init` 后应用工作区内的 skill 为准。

## ID 模型

- `app_id` 是妙搭应用 ID，通常以 `app_` 开头；`cli_` 不能作为有效 ID 发起 role 网络请求。下面“`cli_` 硬停止规则”允许原样执行一次 role 命令，仅用于触发本地 validation，不能继续查映射或写资源。
- `role_id` 是应用内角色的稳定标识，用于角色详情、更新、删除和成员管理。
- CLI 接受的 `role_id` 必须匹配 `[A-Za-z0-9_-]{1,64}`；不要使用空格、斜杠、中文或 URL 特殊字符。
- `role_id` 同一 app 内唯一；创建角色时可省略，由服务端生成。
- 只有用户或权限设计明确要求稳定可读 ID 时，才在创建角色时传 `--role-id`。
- 不要把 `role_id` 当用户、部门、群、应用 ID，也不要把它当后端内部 ID。

用户已给出格式正确的成员 open ID 时直接使用，不要反查显示名或层级：`ou_` 传 `--users`，`od-` 传 `--departments`，`oc_` 传 `--chats`。role 场景里的“回读部门成员”是指用 `+role-member-list` 验证角色返回的 `departments` 数组，不是展开该部门下的全部用户；除非用户另行明确要求通讯录详情，否则不得调用 contact API、不得追加 contact scope，也不要执行 `auth status`、`schema` 或 skill 搜索来验证已给出的 open ID。

### `cli_` 硬停止规则

> [!CAUTION]
> 用户要求 role 操作但给出 `cli_...` 时，不要尝试查映射或猜对应的 `app_...`。只执行一次用户原本要求的 `+role-*` 命令，让 role 命令的本地 app-id 护栏返回结构化错误，然后停止并要求用户提供 `apps +list` 中真实的 `app_...`。

正确流程（以角色列表为例）：

```bash
lark-cli apps +role-list --app-id cli_xxx --as user --format json
```

预期是本地错误：`type=validation`、`subtype=invalid_argument`、`param=--app-id`，hint 引导改用 `lark-cli apps +list` 返回的 `app_...`；该命令不得向 `/apps/cli_xxx/roles` 发请求。转述后立即停止。

禁止的绕行包括：

- 调用 `apps +get --app-id cli_xxx` 试探服务端。
- 调用 `whoami`、`schema`、搜索 skill 或执行 `apps +list` 来猜 `cli_... -> app_...` 映射。
- 从多个 `app_...` 候选中按名称或上下文自动挑一个继续 role 请求。

## 身份与执行顺序

- 本页所有真实 `apps +role-*` 命令都显式传 `--as user`；不要依赖 profile 的 `defaultAs=auto`，也不要因为返回信封碰巧显示 `identity=user` 就省略身份参数。
- 写入后的验证命令也显式传 `--as user`，保证写入和回读使用同一身份。
- “先确认、再写入、最后回读”必须严格串行。不要把写命令与写前检查或写后回读并发执行，否则读结果可能和写入时序互相竞争，无法形成可信证据链。
- “逐个”“依次”“串行”是工具调用级约束：前一个 `+role-member-list` / `+role-member-remove` 完整返回后，才能发下一个。不得在同一轮并发工具块中提交多个角色的读取或写入；即使对象互不相同也不例外。
- 多角色成员写入前先保存每个角色完整的 `users`、`departments`、`chats` 基线；写后按相同顺序重新读取并比较。没有写前基线时，不得声称未改变其他成员类型。

## 场景路由

| 用户意图 | 先用 | 判断要点 |
|---|---|---|
| 看有哪些角色 / 按名字找角色 | `+role-list` | 未知 `role_id` 时先列表，不要猜 |
| 查看单个角色 | `+role-get` | 需要已知 `role_id` |
| 新增角色 | `+role-create` | `--role-id` 可选；不需要稳定 ID 时省略 |
| 改角色名称或描述 | `+role-update` | 只能改名称/描述，不要尝试修改 `role_id` |
| 删除角色 | `+role-delete` | 高风险写操作，先确认对象 |
| 看角色里有哪些成员 | `+role-member-list` | 可按成员类型过滤，参数细节看 `--help` |
| 给角色加/移除成员 | `+role-member-add` / `+role-member-remove` | 成员值必须先解析成 open ID |
| 查询某用户命中了哪些角色 | `+role-match-list` | 只需要用户 open_id；不要要求 role_id |

### 只知道角色名称时的详情查询 Recipe

角色名称不是稳定标识。用户只给名称并要求详情时，必须先用 `--name` 做服务端参数 + 本地兜底的精确匹配，再决定是否调用 `+role-get`；不得拉取全量后静默人工挑选，也不得把名称猜成 `role_id`。

```bash
# 1. 精确解析名称，显式传 --name。
lark-cli apps +role-list --app-id <app_id> --name '<exact_name>' --as user --format json

# 2. 仅当 data.total=1 时，使用唯一 data.items[0].role_id 读取详情。
lark-cli apps +role-get --app-id <app_id> --role-id <resolved_role_id> --as user --format json
```

- `data.total=0`：如实报告角色不存在，不调用 `+role-get`。
- `data.total=1`：使用返回的真实 `role_id` 调用 `+role-get`。
- `data.total>1`：返回候选角色的 `role_id/name/description` 让用户消歧；不得按顺序、描述或上下文擅自挑选一个。

## 读取结果保真与分页

- `+role-list` 返回 `has_more=true` 时，必须把本页返回的 `page_token` 作为下一次命令的 `--page-token`，持续查询到 `has_more=false`；最终结果只能来自各页真实 `items` 的合并，不要用 `total` 推测或补造条目。
- 整理角色列表时，每个条目至少保留 `role_id`、`name`、`description`。即使用户只说“按名称和描述整理”，也不能丢掉后续查询和写操作所需的稳定标识 `role_id`。
- 如果真实 `items` 为空，如实返回空列表并说明没有角色；不要为便于展示而编造示例角色。
- `+role-get` 的结果按真实返回值保留完整字段；用户要求创建时间或更新时间时，必须明确返回 `created_at` / `updated_at`，不要只给名称和描述。

不同读取命令的响应字段不可互换：

| 命令 | 角色数据所在字段 | 保真规则 |
|---|---|---|
| `+role-list` | `data.items` | 只用于角色全集与分页 |
| `+role-get` | `data.role` | 保留单个角色完整字段 |
| `+role-member-list` | `data.users` / `data.departments` / `data.chats` | 三个字段都输出；显式空集合以及服务端表示空角色的完整空 `data` 均规范化为 `[]`；部分缺桶、错类型或非法 ID 是无效响应，不能伪装成空基线 |
| `+role-match-list` | `data.roles` | 这是用户实际命中的完整角色对象；保留服务端字段，禁止改名为 `items`，也不要拿 `role-list` 的全集冒充命中结果 |

`+role-match-list` 已返回完整角色对象时，直接从 `data.roles` 得出命中结论。只有用户还要求角色全集或命中结果缺少所需字段时才追加 `+role-list`；若两者都执行，必须分别标注“命中角色 `roles`”和“角色全集 `items`”，不能混成一个结构。

### 按成员类型读取与输出格式保真

- 用户说“只看 / 仅看 / 筛选”某一种成员时，必须在 `+role-member-list` 上使用过滤参数：用户用 `--member-type user`，部门用 `--member-type department`，群用 `--member-type chat`。不得先取完整响应再在 Agent 侧手工摘取某个数组。部分环境不支持 chat 服务端过滤时，CLI 会明确告警并内部回退到完整读取后只输出 chat 投影；Agent 不得自行重试或把该投影当完整基线。
- `--as user` 只选择调用身份，不是成员类型过滤；即使它和 `--member-type user` 都含有 `user`，两者也不能互相替代。
- 带 `--member-type` 的结果是单类型过滤投影；未选类型显示的空数组不代表角色中该类型真实为空。凡是写操作前保存完整基线、写后证明其他类型未变化，都必须省略 `--member-type`，完整读取并比较 `users`、`departments`、`chats` 三个数组。
- 用户明确指定 `table`、`json` 等 CLI 输出格式时，把该格式传给 `--format`，最终答复保留 CLI 的原生输出，不要再重排成另一种表格或结构。尤其是 `--format table` 的结果应直接转发，且只转发一次，不要二次拼成 Markdown 表。
- 原生 table 已经是最终交付物；整个 transcript 只允许一份该 stdout。工具调用结果已显示表格时，下一条助手消息不得再出现 `member_id` / `member_type` 表头或任何成员数据行，只需说明查询完成。不要把它复制到第二个 fenced code block，不要在代码块外再补一张 `| member_type | member_id |` Markdown 表，也不要为了“更易读”二次排序或改列名。
- `+role-member-list` 不分页，不支持 `--limit` 或 `--page-size`。只使用运行时 `--help` 中真实存在的 flags，不从其他 list 命令类推分页参数。

```bash
# 只看用户成员：传过滤参数，不在 Agent 侧手工裁剪完整响应。
lark-cli apps +role-member-list --app-id <app_id> --role-id <role_id> \
  --member-type user --as user --format json

# 用户要求 CLI table 时：直接保留这条命令的原生表格输出。
lark-cli apps +role-member-list --app-id <app_id> --role-id <role_id> \
  --as user --format table

# 若上面的工具结果已在会话中展示 stdout，后续只回复：
# 查询完成，结果见上方 CLI 原生 table 输出。
```

### 完整成员汇总 Recipe

1. 完整分页执行 `+role-list`，直到 `has_more=false`。
2. 按最终角色顺序逐个执行一次 `+role-member-list`；每次等待上一条命令返回，禁止并发读取。
3. 最终逐角色输出 `role_id`、`name`、`users`、`departments`、`chats`。三个成员字段必须是数组；空集合写 `[]`，不得写成“无”“没有”或省略字段。

```yaml
- role_id: <真实 role_id>
  name: <真实名称>
  users: []
  departments: []
  chats: []
```

推荐的角色列表交付格式：

| role_id | name | description |
|---|---|---|
| `<真实 role_id>` | `<真实名称>` | `<真实描述>` |

## 创建角色的串行成功证据

创建响应只证明服务端接受了写入，**不是写后回读**。固定串行执行 `创建 → 详情回读`；创建命令完整返回后，从 `data.role.role_id` 取服务端实际返回的角色 ID，再发起独立读取。

```bash
# 1. 创建角色；只有明确需要稳定 ID 时才传 --role-id。
lark-cli apps +role-create --app-id <app_id> --name '<name>' \
  --description '<description>' --role-id <stable_role_id> --as user --format json

# 2. 使用创建响应 data.role.role_id 的真实值独立回读。
lark-cli apps +role-get --app-id <app_id> --role-id <returned_role_id> \
  --as user --format json
```

只有第 2 步真实返回的 `data.role` 同时匹配目标 `role_id`、`name` 和 `description`，才能声称“已创建并回读确认”。缺少独立 `+role-get` 时，只能报告创建响应，不得把它表述成写后验证。

## 更新角色的串行成功证据

按名称更新角色时，固定使用 `精确名称解析 → 写前详情 → 更新 → 写后详情` 四步。**每条命令完整返回后才能发下一条；不得把 `+role-get` 与 `+role-update` 放进同一个并发工具块。**

```bash
# 1. 精确解析唯一 role_id。
lark-cli apps +role-list --app-id <app_id> --name '<exact_name>' --as user --format json

# 2. 保存写前详情。
lark-cli apps +role-get --app-id <app_id> --role-id <role_id> --as user --format json

# 3. 只提交用户明确要求变更的 name / description。
lark-cli apps +role-update --app-id <app_id> --role-id <role_id> \
  --name '<new_name>' --description '<new_description>' --as user --format json

# 4. 更新成功后重新发起详情查询，核对新值和不变的 role_id。
lark-cli apps +role-get --app-id <app_id> --role-id <role_id> --as user --format json
```

没有第 4 步在写入完成后的真实返回，不得声称“已回读确认”。

## 删除角色的成功证据

用户已确认不可逆删除后，按下面顺序执行，不要并发：

如果用户只说“删除这个角色”而没有明确表达“确认不可逆删除”，此处的前置条件尚未满足：先返回精确 app、role、当前成员范围和影响，等待用户确认，不得自动补 `--yes`。用户已在原始请求中明确写出“确认可以执行不可逆删除”时无需重复询问。

```bash
# 1. 写前确认对象确实存在。
lark-cli apps +role-get --app-id <app_id> --role-id <role_id> --as user

# 2. 删除指定 role_id。
lark-cli apps +role-delete --app-id <app_id> --role-id <role_id> --yes --as user

# 3. 删除成功后按原名称精确回查，并确认目标 role_id 已不存在。
lark-cli apps +role-list --app-id <app_id> --name '<exact_name>' --as user --format json
```

- 第 2 步以 CLI 成功信封中的 `deleted=true` 和匹配的 `role_id` 作为本次请求回执。服务端删除接口可能返回空 `data`，此时这两个字段由 CLI 基于成功状态补齐；若服务端显式返回 `deleted=false` 或不匹配的 `role_id`，CLI 会报 `invalid_response`，不得声称成功。
- 第 3 步要求完整检查 `data.items`，确认目标 `role_id` 已不存在；只有不存在其他同名角色时才要求 `data.total=0` / `data.items=[]`。删除后 `+role-get` 若只返回模糊的 `2200/Internal Error`，不能单独证明对象不存在，必须改用精确名称列表复核。
- 如果写前检查或删除响应已经是“角色不存在”，只能报告 `already_absent` / “本次没有可删除对象”；不能把“当前不存在”表述成本次成功删除。
- 回读不存在只是删除后的补充验证，不能替代第 2 步的成功回执。

## 成员规则

- 添加或移除成员前，必须把用户、部门、群解析成 `open_id` / `open_department_id` / `open_chat_id`。
- 当前 CLI 会校验成员 ID 前缀：`--users` 只接收 `ou_...`，`--departments` 只接收 `od-...`，`--chats` 只接收 `oc_...`。
- 单次成员 add/remove 最多接收 100 个 ID。超过上限时 CLI 在网络请求前失败且不会自动拆批；要求原子变更时应缩小集合或让用户重新确认单独设计的多批流程，不能按类型或解析进度部分写入。
- 不要把姓名、邮箱、部门名或群名直接传给成员 flags。
- “张三命中了哪些角色”这类需求走 `+role-match-list`，不是逐个 `+role-member-list` 扫描。
- 用户要求“把某人设为管理员/审核员/某业务角色”时，先定位或创建角色，再添加成员。
- `+role-member-add` / `+role-member-remove` 都是写操作；评测、排查、方案演示或用户明确说“预演/不要真实执行”时，命令模板必须带 `--dry-run`，不要输出会直接改成员关系的命令。
- 当用户只提供姓名、部门名或群名时，先明确告诉用户：`role-member-add` 只能接收 `open_id` / `open_department_id` / `open_chat_id`，不能直接传名称；然后再执行名称到 open ID 的解析。
- 演示后续 `role-member-add` 命令但还没有真实 `role_id` 时，`--role-id` 必须使用 `<创建角色返回的role_id>` 这类占位符；不要编造 `role_123`、`role_xxx` 等看起来真实的 ID。

### 成员命令格式

`role-member-add` 的 lark-cli 命令名和参数必须按下面格式写。不要套用 API 层的 `member_type` / `member_id` 思路，也不要写成 `role-member add`、`--app-token`、`--member-type` 或 `--member-id`；这些都不是当前 CLI 的参数。

```bash
# 用户、部门、群按类型分组传入；多个值用逗号分隔。
# 所有名称必须先解析完成；只执行这一条 add，不要按类型拆成部分写入。
lark-cli apps +role-member-add \
  --app-id <app_id> \
  --role-id <role_id> \
  --users <user_open_id> \
  --departments <open_department_id> \
  --chats <open_chat_id> \
  --as user \
  --dry-run
```

如果用户现在只有部门名和群名，先说明不能直接调用，再给出拿到 ID 后的模板：

```bash
lark-cli apps +role-member-add \
  --app-id <app_id> \
  --role-id <审核员的role_id> \
  --departments <市场部的open_department_id> \
  --chats <项目沟通群的open_chat_id> \
  --as user \
  --dry-run
```

### 成员 ID 解析

- 用户姓名或邮箱：读 [`lark-contact`](../../lark-contact/SKILL.md)，用 `lark-cli contact +search-user --query "<姓名或邮箱>" --as user` 拿 `open_id`；如果命中多个人，先把候选给用户确认，不要默认选第一条。
- `--query` 一次只接收一个姓名或邮箱。多个用户必须按用户给出的顺序逐个、串行查询；不要把两个名字用“和”、逗号或其他自然语言连接成一次 `--query`，也不要在有副作用的成员流程里用后台/并发批量查询代替逐个取证。
- 如果用户已经给出某人的 `ou_...`，直接使用该 `open_id`，不要再强制走通讯录搜索。若通讯录搜索返回 `contact:user:search` missing_scope，停止名称解析和后续写入；仅在用户已提供可验证 `open_id` 时使用该 ID，否则明确要求用户补充 `open_id`。
- 已知 `ou_...`：可直接作为 `--users`；需要核验身份时用 `lark-cli contact +search-user --user-ids <open_id> --as user`。
- 部门和群：如果用户没有提供 `open_department_id` / `open_chat_id`，不要猜 ID；先用对应领域命令或让用户提供可验证的 open ID。
- 添加多个成员时先按类型分组：用户进 `--users`，部门进 `--departments`，群进 `--chats`；不要混进同一个 flag。
- 多类型添加必须是原子编排：总数不超过 100 且全部名称均唯一解析成功后，再用一次 `+role-member-add` 同时传三类 flags；任一解析失败或总数超限就停止，不得先添加已经解析成功的用户或群，也不得自动拆批。

按多个用户名称执行成员写入时，对每个名称分别使用：

```bash
lark-cli contact +search-user --query '<单个姓名或邮箱>' \
  --exclude-external-users --page-size 30 --as user --format json
```

每条查询都必须完整返回，并且只能在 `data.users` 中得到 `localized_name` 与输入精确相等的唯一条目；保存该条目的 `open_id` 后再查下一个用户。任一查询返回 0 条、多条未消歧、报错、后台执行或空 stdout，都必须停止后续成员写入。不得一边解析用户一边并发读取角色基线，也不得在解析结果未返回时声称“已经拿到 open ID”。

### 部门名称解析 Recipe

用户只给部门名称时，使用下面的唯一推荐读取路径，把名称解析成 `open_department_id`。解析命令必须完整返回后才能读取基线或执行成员写入；不得把它与其他命令并发或放到后台。

```bash
lark-cli api POST /open-apis/contact/v3/departments/search \
  --params '{"user_id_type":"open_id","department_id_type":"open_department_id","page_size":50}' \
  --data '{"query":"<部门名称>"}' \
  --as user --format json
```

这个搜索接口可能不返回 `name`。必须把用户给出的完整部门名称原样放入 `query`，检查 `has_more` / `page_token`、拉完全部页，再按不同的 `open_department_id` 判定：

- 全部结果为 0 个 ID：报告未找到，不执行成员写入。
- 全部结果只有 1 个不同 ID：确认它以 `od-` 开头后使用；若条目带 `name`，还必须与用户输入完全相等。响应缺 `name` 时，只能说明它是完整 query 的唯一搜索结果，不能声称已比较名称字段。
- 全部结果有多个不同 ID：要求用户提供 `open_department_id` 消歧，不默认选第一条。
- 不得为了补出 `name` 自动调用 `GET /open-apis/contact/v3/departments/{id}` 或追加 scope；详情读取不是当前名称解析的前置条件。
- 请求报错、缺 scope、仍在后台、stdout 为空、分页未完成或响应缺 `open_department_id`：都视为解析未完成，停止写入；不得根据“角色当前只有一个部门成员”反推该 ID 就是用户给出的部门名称。

按名称新增或移除部门时，证据链必须严格串行：`名称解析成功 → 无 --member-type 的完整成员基线 → add/remove → 无 --member-type 的完整成员回读`。只有前后完整数组证明 `users` / `chats` 相等时，才能声称其他成员类型未受影响。

## 高风险操作

- `+role-delete` 和 `+role-member-remove` 是高风险写操作。不确定对象时先 `--dry-run`，不要自动补 `--yes`。
- `+role-member-add` 虽然不是删除，但仍会修改真实成员关系；没有用户确认真实执行前，也先 `--dry-run` 展示计划。
- 只有用户明确要求清空角色成员时，才使用 `+role-member-remove --all`。
- 用户明确要求“预演清空成员”时，即使当前角色成员为空，也可以执行 `+role-member-remove --all --dry-run` 展示请求体；dry-run 用来验证命令格式和影响范围，不会真实清空。
- 即便用户说“直接做”，删除角色、清空成员、批量移除成员也必须先确认 app、role、成员范围和后果；确认后才加 `--yes`。
- 如果只是让别人能打开应用链接，不要删除/创建 role，回到 access-scope。

### 清空成员的完整验收 Recipe

清空成员不等于删除角色。用户明确确认清空后，严格串行执行：

1. 无 `--member-type` 执行 `+role-member-list`，保存三类成员基线。
2. 只执行一次 `+role-member-remove --all --yes`；`--all` 与 `--users` / `--departments` / `--chats` 互斥，不能同用。
3. 再次无过滤执行 `+role-member-list`，确认 `users=[]`、`departments=[]`、`chats=[]`。
4. 执行 `+role-get`，确认原 `role_id` 仍存在且角色详情未被删除。

缺少第 3 步不得声称全部成员已清空；缺少第 4 步不得声称“只清空成员、角色仍保留”。不得用 `+role-delete` 代替清空。

### 从所有角色移除指定群的安全 Recipe

当用户要求“检查全部角色，只从包含目标 `oc_...` 的角色移除该群”时，固定执行：

1. 完整分页 `+role-list`。
2. 按角色顺序逐个执行 `+role-member-list`，保存每个角色写前的三个成员数组；不得并发。
3. 只有当前角色的 `chats` 真实包含目标群时，才对该角色执行 `+role-member-remove --chats <oc_...> --yes`；一次只写一个角色，等待成功后再处理下一个。禁止 `--all`，禁止带 `--users` 或 `--departments`。
4. 每次写后立即回读当前角色；全部写完后再按相同顺序完整回读所有角色。
5. 验收同时证明：目标群不再出现在任何 `chats` 中，且每个角色的 `users` / `departments` 与写前基线相等。若缺少任一证据，只报告已观察到的结果，不声称“其他成员未变化”。

## 自查

- 是否把 `cli_` 飞书应用 ID 当成 `app_id`？
- 真实角色命令及其回读是否都显式传了 `--as user`？
- 是否在不知道 `role_id` 时直接猜了一个？
- `+role-list` 是否翻页到 `has_more=false`，且最终逐项保留了 `role_id`、`name`、`description`？
- `+role-match-list` 是否保留 `data.roles`，没有与 `role-list` 的 `data.items` 混用？
- 成员汇总是否为每个角色显式输出 `users`、`departments`、`chats` 数组，空集合仍为 `[]`？
- 用户要求逐个/串行时，是否真正等待每个工具调用完成，且写前保存、写后比较了三类成员基线？
- 删除是否严格串行，并同时拿到 `deleted=true`、匹配的 `role_id`，以及删除后目标 `role_id` 不再出现在完整同名结果中的回读证据？
- 创建角色时是否只有在需要稳定 ID 时才传 `--role-id`？
- 是否尝试修改 `role_id`？如果有，停止。
- 成员入参是否已经解析成 open ID？
- 是否把 access-scope 当成应用内 RBAC？

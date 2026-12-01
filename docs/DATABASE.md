# 数据库演进草案

## Schema 39：私人书库

`shelf_books` 以 `user_id + sha256` 唯一索引防止重复上传，按账号和 `deleted_at` 区分可用书架与回收站。原文件、可用封面和书目同一条 SQLite 记录提交。列表和文本导出仅查询元数据。上传在单条写入语句内检查总容量，书目更新和回收动作使用 `version`。

沿用启动前备份和幂等 AutoMigrate。在 SQLite 整库备份中，书籍原文件和元数据随同一快照保存。见 [私人书库](LIBRARY.md#私人书库)。

## Schema 18：Workspace Home 与 Inbox

新增 `inbox_items` 表：`user_id`、原始 `content`、`inbox / processed / archived` 状态、`manual / url / system` 来源类型、可选 `source_url`、处理目标类型/ID，以及创建、更新、处理和归档时间。按 `(user_id, status, created_at DESC)` 建立列表索引。各行始终按当前用户过滤；Inbox 与 Course/Project 生命周期相互独立。

升级只新增表和索引，不改写既有项目、课程或学习记录。Schema 版本增加后，`database.Open` 按现有流程先生成 SQLite 迁移前备份，再执行可重复的 `AutoMigrate` 并更新 metadata；回滚到旧程序时旧程序忽略新表。项目任务转换不引入额外字段，在单事务中创建 `project_tasks` 行并设置 InboxItem 的 `processed_to_type/processed_to_id/processed_at`。

JSON 导出新增 `inbox_items`；Markdown 导出增加收集箱段落。导出不包含凭据或 AI 密钥。

## Schema 17：Project Kanban Workspace

projects 增加 description / icon / accent / archived_at，项目可归档并恢复；project_tasks 增加 description / sort_order / priority / due_date / completed_at。任务状态为 inbox / next / doing / done，排序按当前用户的状态列稳定计算。原 is_next_action 保留为历史列，新业务规则不依赖它；旧部分唯一索引已移除。任务读取和更新仍通过 Project 的 user_id 校验归属。

启动先备份旧数据库，再执行加法迁移。旧 todo 按下一步标记映射成 inbox 或 next，doing / done 保留；旧完成时间由 updated_at 近似回填。任务 ID 和项目 ID 不变，重复启动不重复转换。迁移及产品语义见 [PROJECTS.md](PROJECTS.md)。

## Schema 16：项目执行中心

`projects` 保存 `user_id`、标题和 `active / paused / completed` 状态；`project_tasks` 保存标题、`todo / doing / done` 状态与下一步行动标记。任务归属项目，项目归属用户；所有读写先校验当前登录用户的项目所有权。数据库部分唯一索引保证每个项目最多一个下一步行动。完成任务时自动撤销其下一步标记。

启动时通过可重复执行的 `AutoMigrate` 和 `CREATE UNIQUE INDEX IF NOT EXISTS` 建表建索引；Schema 15 升级前由既有备份流程自动生成 SQLite 快照。项目不修改课程、学习或 AI 数据，旧应用可忽略新表。JSON/Markdown 导出包含项目与任务；SQLite 备份自然包含新表。

## 用户与数据归属

`users` 保存登录账号、角色和状态，`sessions` 只保存会话令牌哈希。`courses.user_id` 是个人知识世界的归属边界，课程下的学习和认知数据通过 `course_id` 隔离。首个管理员由环境变量引导创建，迁移时没有归属人的旧课程会自动归属该管理员；管理员创建的新用户默认没有课程。

Schema 15 增加 `users`、`sessions`，并为 `courses` 和领域初始化草稿增加用户归属。启动时若配置了 `APP_USERNAME` / `APP_PASSWORD_HASH`，会幂等创建首个管理员并把没有归属人的旧课程迁移给该管理员；密码只保存 bcrypt 哈希，会话只保存令牌哈希。

从 Schema 14 或更早版本升级时，已有课程或领域草稿的 `user_id` 缺失。SQLite 新增非空列必须提供默认值，因此这两列以 `DEFAULT 0` 加法迁移，再由引导管理员将归属为 0 的旧数据接管；不改动原有课程、草稿和学习记录。

## 当前已实现

### courses

- id
- user_id
- name
- description
- goal
- status
- progress
- current_unit
- current_unit_id
- current_lesson_id
- last_studied_at
- created_at
- updated_at

## Phase 2 已实现

- `course_units`：课程模块，包含目标、排序和 `pending` / `learning` / `completed` 状态。
- `lessons`：最小可提问知识点，包含核心问题、期望理解、状态和 `assessment_target_level`；后者限制一次评价最多能证明的认知层级。
- `lessons` 的静态结构字段：`is_core`、`content_role`、`depth_level`，分别表示核心/扩展、课程内容角色和课程设计深度；不表示用户掌握层级。
- `lesson_relations`：保存同一 Course 内 Lesson 之间的 `prerequisite`、`extends`、`application`、`related` 关系，并以 Course、起点、终点和关系类型组合唯一。
- `learning_turns`：问题、回答、结构化评价快照、Provider、模型、Prompt 版本、掌握度和复习标记；数组和误区以 JSON 字符串保存。
- `mastery_records`：知识点掌握度、回答次数、错误次数、复习标记和下次复习时间。
- `misconceptions`：保存 AI 明确识别的 active 误区，并按课程、Lesson 和理解文本精确去重。
- `ai_evaluation_runs`：记录 Provider、模型、Prompt 版本、调用状态、重试次数、延迟、Token、原始模型 content 和安全错误代码。
- `cognitive_states`：每个 Lesson 的个人认知层级、状态、理解摘要和最近评价时间。
- `cognitive_evidences`：绑定 LearningTurn 的认知证据，记录证据类型、认知层级、正负极性和来源；`learning_turn_id + evidence_index` 组合唯一。
- `cognitive_state_events`：记录认知状态每次成功更新的前后层级、状态、摘要和原因，详情 API 默认按最新 20 条倒序返回。

`learning_turns` 额外保存 `demonstrated_level`、`user_understanding_summary` 和 `cognitive_evidence` JSON 快照；旧 Phase 2/3 记录这些字段为空是合法的。

所有表通过 GORM `AutoMigrate` 初始化。营养学、逻辑与科学思维、心理学示例课程、模块和知识点在同一事务中按课程名/模块标题/知识点标题幂等创建或修复；LessonRelation 按 Course、起点、终点和关系类型幂等插入。当前 ID 以整数外键字段保存，不使用字符串记录当前知识点。

测试知识世界扩充只写入静态课程结构。已有营养学 Lesson（尤其是 `口渴是否是可靠的饮水依据`）按现有标题复用 ID，已有 Course 的当前 Lesson 和课程状态不被重置；新 Course 以 0% 和首个 Lesson 初始化。Seed 不创建 `learning_turns`、`mastery_records`、`misconceptions`、`cognitive_states`、`cognitive_evidences`、`assessment_challenges` 或其它用户历史数据。

Phase 4 的 prerequisite 子图由 Knowledge Graph Service 做 DAG 校验；root、leaf 和拓扑顺序只描述课程结构，不代表用户已掌握或自动解锁条件。原 Phase 2 Unit ID 保留并作为饮水信号 Unit，现有 `口渴是否是可靠的饮水依据` Lesson ID 保持不变。

提交回答时，先完成 Provider 返回值的 JSON 解析、目标层级和证据业务校验，再在同一数据库事务中写入 `learning_turns`、`mastery_records`、`misconceptions`、`cognitive_states`、`cognitive_evidences`、`cognitive_state_events` 和成功的 `ai_evaluation_runs`。AI 失败或认知数据写入失败时只保留 failed 审计，不创建成功学习记录，也不更新掌握度。

Phase 2 旧记录的新字段允许为空；历史读取会将缺失数组规范为空数组，不会重新调用 AI。

## Schema 13：核心学习闭环审计

- `learning_turns.idempotency_key`：可空、唯一；旧记录保持 NULL，新写入用于回答、迁移挑战和误区复测的幂等重放。
- `learning_turns` 增加 `evidence_used`、`confidence`、`uncertainty`、`recommended_next_action`、`transfer_challenge_eligible`，保存评价当时的完整解释快照。
- `learning_turns.mastery_score_before` / `mastery_score_after`：保存该轮写入前后的累计掌握度；原 `mastery_score` 继续表示本次评价分。
- `assessment_challenges.idempotency_key` 与 `challenge_attempts.idempotency_key`：可空、唯一；防止挑战生成和挑战作答因重试重复写入。
- `challenge_attempts.explanation`：保存挑战评价解释，不再只依赖 LearningTurn 读取。

所有变化均为增加列/索引的 `AutoMigrate`，不删除、不重排、不回填既有行。旧行按零值兼容，完整迁移与回滚策略见 [`LEARNING_LOOP.md`](LEARNING_LOOP.md)。

## Schema 14：可操作知识工具

- `course_units.blueprint_unit_id`：可空、非唯一的稳定 ID 关联；一个蓝图区域可以拆成多个正式课程区域。启动时仅从已应用 BlueprintLesson 到正式 Lesson 的无歧义关系回填，不使用标题；迁移会移除旧版隐式唯一索引。
- `exploration_questions.priority`：`low / normal / high`，旧空值按 `normal` 兼容；状态增加 `later / resolved`。
- `misconceptions.review_status` / `user_note`：保存 AI 推测、用户确认、用户纠正或忽略，以及用户说明；审阅动作追加 MisconceptionEvent，不覆盖旧事件。

迁移只增列、索引和安全回填，不删除 Course、Lesson、LearningTurn 或认知证据。迁移前自动备份，回滚时旧应用可忽略新增列。详细契约见 [`OPERABLE_LEARNING_TOOLS.md`](OPERABLE_LEARNING_TOOLS.md)。

## Phase 7 Exploration Engine

- `exploration_directions`：保存源/目标 Lesson、相邻/跨域/陌生方向、评分、规则原因、状态和 AI/规则生成 provenance。
- `exploration_questions`：保存从方向产生的深化、连接、挑战或陌生知识问题，以及 open / exploring / archived 状态。

两张表由 `AutoMigrate` 可重复执行创建，不修改既有 Course、Lesson、LessonRelation 或 Phase 1~6 历史。方向打开只更新自身状态；目标 Course 的 `current_lesson_id` 不在探索流程中写入。探索导航也不创建 LearningTurn、CognitiveEvidence 或 CognitiveState。

当前没有 `CrossCourseLessonRelation` 表。为保证测试知识世界在没有用户误区记录时仍能验证 `cross_domain`，服务层使用有限的静态跨课程 taxonomy bridge；它不写入用户状态、误区或学习记录，也不替代未来独立的跨课程关系模型。

## Phase 6 新增

- `assessment_challenges`：保存 `transfer` / `misconception_recheck` 的独立题面、场景、评价标准、目标层级、目标误区、状态和生成 Provider 审计。
- `challenge_attempts`：每个 Challenge 最多一个回答，保存回答、结果、demonstrated level、是否通过、反馈和误区验证快照；通过 `challenge_id` 唯一约束防止重复提交。
- `misconception_events`：保存误区的 `observed`、`resolved`、`reopened` 生命周期事件，并可绑定 LearningTurn / Challenge。
- `misconception_pattern_links`：保存误区到固定 reasoning pattern 的关联；`misconception_id + pattern_key` 唯一，单次 AI 评价最多两个 pattern。

`learning_turns` 增加 `turn_kind` 和可空 `challenge_id`；`ai_evaluation_runs` 增加 `run_type`，区分 lesson evaluation、challenge generation 和 challenge evaluation。所有新增表由 `AutoMigrate` 可重复执行创建，不回填旧挑战、旧误区 pattern 或旧认知证据；现有 Lesson ID、LearningTurn、Misconception 和 AI 审计记录保留不变。

## Phase 10 Dogfooding Readiness

- `system_metadata`：保存当前 schema version、最近迁移时间和应用版本；启动迁移前若检测到旧 schema，会先执行 SQLite `VACUUM INTO` 备份。
- `api_tokens`（schema 33）：`sha256` 存储的外部采集凭证，`scopes` 目前仅 `capture:inbox`，`expires_at` 必填、`revoked_at` 撤销即失效；明文只在创建响应出现一次。详见 [CAPTURE_API.md](CAPTURE_API.md)。
- `tool_states`（schema 32）：`user_id + tool_key` 唯一的 JSON 文档表，`state_json` 为工具自有格式（后端不解析内容），`revision` 做乐观锁；目前只登记 `fefw-planner`（挖角手帐），未知 key 返回 404，文档上限 512 KiB。
- SQLite 备份文件位于独立 backup 目录，文件名带 UTC 时间戳，按 `BACKUP_RETENTION_COUNT` 保留最近备份。
- JSON / Markdown 导出从结构化表生成，不包含 API Key、密码哈希或系统元数据；AI 调用原始响应不进入个人导出快照。
- Restore CLI 和设置页恢复都只接受通过 `integrity_check` 的 SQLite 文件；设置页会先固定所选快照并要求逐字确认，重启后在无活动连接时创建 pre-restore 备份，再通过临时文件原子替换目标库。失败请求不会删除现有学习数据，也不会自动重试形成重启循环。
- Diagnostics 和 Consistency Report 都是只读能力；一致性检查不自动修复任何数据。
- `DELETE /api/v1/courses/:id` 的课程删除在单事务中清理 Course、CourseUnit、Lesson、蓝图、课程草案、学习/认知/挑战/误区/探索记录和 Grounding 连接；KnowledgeSource 与 SourceEvidence 是跨课程共享资产，不随课程删除。
- `ai_configurations` 是单例系统配置，保存当前 AI Provider、Base URL、Model 和 API Key。API Key 不进入 JSON/Markdown 导出，也不会由 API 返回，只返回是否已配置；配置 API 更新运行时 Provider，不需要重启。

后续仍不新增 Agent、搜索、RAG、向量或自动扩图能力。

## Phase 8 Curriculum Construction & Coverage

- `curriculum_blueprints`：课程蓝图版本、领域、学习目标和临时核验状态。
- `curriculum_blueprint_units` / `curriculum_blueprint_lessons`：蓝图节点及其 core / recommended / optional 重要性；`applied_lesson_id` 只建立蓝图到正式 Lesson 的映射。
- `curriculum_blueprint_units.expansion_status`：记录 Unit 是 `unexpanded`、`expanding` 还是 `expanded`。展开只增加 BlueprintLesson 和 BlueprintRelation，不直接创建正式 Lesson。
- `curriculum_blueprint_relations`：蓝图内部关系，Apply 前验证 prerequisite DAG。
- `curriculum_drafts`：待人工审核的 ChangeSet、生成来源、Provider/Model/Prompt 版本和 Apply 状态。

`curriculum_blueprint_lessons` 继续以 `(blueprint_id, key)` 保证稳定语义 Key 唯一。`curriculum_drafts` 的 `blueprint_unit_id` 与内部 `pending_key` 用于记录目标区域；处于 `generating` 或 `draft` 状态的相同生成范围由部分唯一索引保护，避免双击、重试或并发请求产生多份待审核草案。

Coverage 是学科结构事实，不使用 `CognitiveState`、`CognitiveEvidence`、`MasteryRecord` 或 `LearningTurn`。AI 只写 Draft；Apply 使用事务新增正式 CourseUnit/Lesson/Relation 并更新映射，既有 ID、CurrentLesson、学习历史和个人认知数据保持不变。

显式切换 CurrentLesson 更新 `courses.current_unit`、`current_unit_id` 和 `current_lesson_id`；若旧状态仍是 `initializing`，同时修复为 `learning`，但不覆盖 `paused` / `completed`。下一课计算只读课程结构、LessonRelation 和已有学习/认知证据，不因推荐或切换创建任何个人学习记录。

课程列表的生成度、学习覆盖度和理解掌握度不新增持久化列，而是从 Blueprint 映射、LearningTurn/CognitiveState 和认知层级分别计算。旧 `courses.progress` 仅保留 API/旧客户端兼容，当前前端不再展示它。详细契约与旧数据修复边界见 `docs/DATA_CONSISTENCY.md`。

## Phase 9 Source, Credibility & Grounding

- `knowledge_sources`：跨课程复用的来源登记，包括来源类型、书目信息、URL/DOI/ISBN、访问状态和人工核验状态；通过 DOI、ISBN、规范化 URL 或标题/机构/年份避免重复。
- `source_evidences`：来源中的人工录入证据片段，保存定位、可选短摘录、摘要、语言、提取方式和证据核验状态。
- `grounding_links`：把 SourceEvidence 连接到有限的 Grounding Target（`curriculum_blueprint`、`blueprint_lesson`、`lesson`），记录 supports / contradicts / qualifies、强度、理由、审核状态和审核时间。
- `source_credibility_assessments`：按权威性、方法质量、直接性、时效性和独立性保存来源评估；评分表示“用于当前目标的可信度判断”，不表示事实真值，也不自动替代人工审核。
- `grounding_review_events`：保存目标状态重算前后的审计事件。

Grounding 状态由统一服务按审核后的连接和来源评估重算：存在审核后的矛盾连接为 `conflicted`；有审核后的支持连接但缺少合格来源评估为 `partially_grounded`；有中/高强度支持、审核后的连接和来源总体评分至少 60 才为 `grounded`；没有审核支持为 `ungrounded`。Blueprint 的状态由其直接连接与子节点聚合，不覆盖 Phase 8 的个人认知或课程主线状态。

Grounding Coverage 是来源覆盖事实，只统计 BlueprintLesson / 正式 Lesson 的审核连接、证据、来源和冲突；Curriculum Coverage 只统计蓝图到 Lesson 的结构映射；Personal Cognitive State 只统计用户学习证据。三者不互相推导。

## Phase 7 preparation

当前已完成测试知识世界扩充和 Exploration Engine：营养学 8 个 Lesson、逻辑与科学思维 3 个 Lesson、心理学 3 个 Lesson。跨课程候选由 Exploration Service 计算，仍不新增 `CrossCourseLessonRelation`；`LessonRelation` 继续只表达同 Course 内结构。

## Schema 19：轻量课件与自然对话

新增 `lessons.content` 可空文本列，既有 AutoMigrate 与迁移前自动备份负责升级，不回填或覆盖历史课件。`Lesson.status=skipped` 和 `LearningTurn.turn_kind=conversation` 复用已有字段；pending 消息、回复、原文理解证据与 AI 调用审计持久化在原有表中。完成/跳过与课程定位在同一事务内保存，不写入掌握分。旧二进制不能解释新状态与轮次，精确回滚须停止写入并恢复升级前备份；升级后的新记录应先导出保留。完整契约见 [LEARNING_LOOP.md](LEARNING_LOOP.md)。

## Schema 20：轻量记录与统一捕获

新增 `lightweight_records`：内容、用户 ID、可空真实项目 ID、可空唯一来源 Inbox ID、外部链接与显示名称、创建/修改/归档时间。来源唯一约束避免重复保存；可空 `creation_key` 与用户组合唯一，用于直接新增项目记录的失败重试；无项目或 Inbox 的级联删除，归档项目不影响记录生命周期。关联项目在写入事务中校验存在及归属，不改变 Project/Task 表。

`inbox_items` 增加可空 `capture_key`，与 `user_id` 组合唯一。旧行保持 NULL，多次空键捕获仍合法；新客户端重试相同内容使用相同键，服务端返回原始行。状态仍为 `inbox / processed / archived`，通过 `processed_to_type=task / record` 区分去向，兼容旧任务转换记录。原内容不被记录编辑覆盖；转换事务失败全部回滚。

启动按既有版本检测先创建迁移前 SQLite 备份，再使用可重复 `AutoMigrate` 添加表、列、索引并更新版本。重复启动不会新增或改写用户记录。回退优先停止服务并恢复迁移前备份再运行旧版；直接使用旧版不支持本轮记录操作，并可能降低 metadata 版本，因此不作为推荐回退路径。本轮无需新增配置或第三方依赖。


## Schema 21：生活档案

新增 `life_events`（发生日期、主/次领域、里程碑、可选目标及真实来源 ID/标题快照）、`life_goals`（理由、当前判断、状态及可选项目）、`life_goal_entries`（阶段判断、原因、状态前后值和日期）。日期保存为已校验的 `YYYY-MM-DD` 文字，采用用户本地日历。请求键与来源键建立唯一索引，Inbox 转换及状态历史在单事务中提交。来源不配置级联删除，项目归档/课程删除不会丢失生活事实。

既有迁移前整库备份、重复 AutoMigrate、JSON/Markdown 导出覆盖新数据；旧 Inbox 模型只增加 `life_event` 处理类型，原始内容不修改。详见 [LIFE_ARCHIVE.md](LIFE_ARCHIVE.md)。

## Schema 22：财务档案

新增 `finance_ledgers`（真实来源账本与 revision）、`finance_transactions`（账本/钱迹 ID 唯一、金额整数分、币种、原始 18 字段）、`finance_batches`（后端预览、范围声明、统计和导入/撤销状态）、`finance_changes`（完整前后快照）。AutoMigrate 可重复执行，升级前自动备份，不改写旧生活或业务数据。SQLite 备份恢复覆盖全部新表，JSON 包含原始财务字段及撤销快照。计算口径、缺失确认与顺序撤销见 [FINANCE_ARCHIVE.md](FINANCE_ARCHIVE.md)。


## Schema 23：资产快照

新增 `asset_snapshots`，用户/日历日期唯一；四类资产及总负债为可空整数分，NULL 表示未记录，零是明确记录。另含备注、乐观版本、创建与修改时间。总额和范围由服务层计算，不保存可漂移的累计总额。与钱迹账本无关联或级联操作。沿用迁移前备份及可重复 AutoMigrate，整库恢复包含新表，JSON/Markdown 导出扩展资产记录。规则见 [ASSET_ARCHIVE.md](ASSET_ARCHIVE.md)。

## Schema 24：目标财务参考

新增 `goal_asset_references`，目标/快照联合唯一，说明与日历判断日期独立保存，version 用于编辑/解除并发校验。外键对快照 RESTRICT、对目标 CASCADE。旧目标、阶段、资产和账本不改写；升级前沿用整库备份，整库恢复及 JSON/Markdown 导出包含关联。详见 [GOAL_FINANCIAL_REFERENCES.md](GOAL_FINANCIAL_REFERENCES.md)。

## Schema 25：月度生活回顾

新增 monthly_reviews（用户/年月唯一）与 monthly_review_facts（冻结事实和已确认历史）。任务新增可空 actual_completed_at；项目、课程、课时新增可空 completed_at。旧日期不回填新字段，原任务 completed_at 保留。升级前沿用整库备份和重复安全 AutoMigrate；月度数据、日期及历史均纳入整库恢复与导出。参见 [MONTHLY_REVIEW.md](MONTHLY_REVIEW.md)。

Schema 26 新增 library_collections/library_sections/library_pages，见 [资料库设计](LIBRARY.md)。专题属用户，分组只一层；页面分组可空，标签与多来源为 JSON 文本。专题删除事务清理，分组非空须显式移回根目录，不改正文或稳定 ID。沿用整库备份/恢复。

### Schema 27：任务归档

`project_tasks` 新增可空、有索引的 `archived_at`，使用既有 AutoMigrate 和升级前备份机制。旧行保持 NULL，不回填完成时间，不修改状态或历史。无需新表。项目归档与任务归档互相独立。

### Schema 28：资料库本地图片

新增 `library_images` 保存 ID、用户归属、存储名、MIME、大小、宽高、哈希、展示名称与创建时间；实际图片保存在数据库同级 uploads/library 下。沿用 AutoMigrate 与升级前一致性备份，不改已有页面正文。完整 ZIP 备份及恢复包含元数据和所有登记图片；旧 `.db` 备份明确为仅数据库。

## Schema 29：项目场景

使用既有启动迁移机制，版本由 28 升至 29；旧库按 schema version 在 AutoMigrate 前创建备份。仅 projects 新增非空 context，SQL 默认值为 unclassified，并建立 idx_projects_user_context(user_id, context)。现有项目全部保留未分类，既有 tasks 表无需变更；没有按项目名猜测或任务事实回填。

重复启动不重写已设置的 work/life。project_context_migration_test.go 从无 context 的旧项目表验证默认值、索引、重复迁移、备份先于变更及任务 ID/排序/完成信息保留。运行环境数据库未在开发验证中打开或迁移；测试使用临时库。

## Schema 30：任务计划日期

仅 project_tasks 增加可空 DATE 列 plan_date，索引 idx_project_tasks_plan_date。沿用 Open 的旧版本检测、迁移前媒体/SQLite 备份及 GORM AutoMigrate；NULL 为默认值，没有按截止日期、状态或项目回填计划。ProjectID 非空约束保持，任务 context 不落库。

迁移测试从 schema 29 无 plan_date 的库重复启动，确认历史任务 ID、项目、排序、状态、截止日期、真实完成时间和归档时间保留，NULL 默认、索引与迁移前备份正确。日期读回统一保留数据库原日历日，不先转 UTC 再格式化。开发测试只使用临时库，本轮不打开运行环境数据库或执行生产迁移。

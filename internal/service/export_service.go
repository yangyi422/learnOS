package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"learnos/internal/model"
	"learnos/internal/repository"

	"gorm.io/gorm"
)

type ExportService struct{ db *gorm.DB }

func NewExportService(db *gorm.DB) *ExportService { return &ExportService{db: db} }

type ExportSnapshot struct {
	ShelfBooks            []model.ShelfBook                   `json:"shelf_books"`
	LibraryCollections    []model.LibraryCollection           `json:"library_collections"`
	LibrarySections       []model.LibrarySection              `json:"library_sections"`
	LibraryPages          []model.LibraryPage                 `json:"library_pages"`
	MonthlyReviews        []model.MonthlyReview               `json:"monthly_reviews"`
	MonthlyReviewFacts    []model.MonthlyReviewFacts          `json:"monthly_review_facts"`
	GoalAssetReferences   []model.GoalAssetReference          `json:"goal_asset_references"`
	AssetSnapshots        []model.AssetSnapshot               `json:"asset_snapshots"`
	FinanceLedgers        []model.FinanceLedger               `json:"finance_ledgers"`
	FinanceTransactions   []repository.FinanceExportRow       `json:"finance_transactions"`
	FinanceBatches        []model.FinanceBatch                `json:"finance_batches"`
	FinanceChanges        []model.FinanceChange               `json:"finance_changes"`
	LifeEvents            []model.LifeEvent                   `json:"life_events"`
	LifeGoals             []model.LifeGoal                    `json:"life_goals"`
	LifeGoalEntries       []model.LifeGoalEntry               `json:"life_goal_entries"`
	PeriodCycles          []model.PeriodCycle                 `json:"period_cycles"`
	PeriodSettings        []model.PeriodSetting               `json:"period_settings"`
	IntimacyLogs          []model.IntimacyLog                 `json:"intimacy_logs"`
	SpecialDates          []model.SpecialDate                 `json:"special_dates"`
	ExportVersion         string                              `json:"export_version"`
	ExportedAt            time.Time                           `json:"exported_at"`
	Courses               []model.Course                      `json:"courses"`
	Units                 []model.CourseUnit                  `json:"course_units"`
	Lessons               []model.Lesson                      `json:"lessons"`
	Relations             []model.LessonRelation              `json:"lesson_relations"`
	LearningTurns         []model.LearningTurn                `json:"learning_turns"`
	Mastery               []model.MasteryRecord               `json:"mastery_records"`
	CognitiveStates       []model.CognitiveState              `json:"cognitive_states"`
	CognitiveEvidence     []model.CognitiveEvidence           `json:"cognitive_evidence"`
	CognitiveEvents       []model.CognitiveStateEvent         `json:"cognitive_state_events"`
	Misconceptions        []model.Misconception               `json:"misconceptions"`
	MisconceptionEvents   []model.MisconceptionEvent          `json:"misconception_events"`
	Challenges            []model.AssessmentChallenge         `json:"assessment_challenges"`
	ChallengeAttempts     []model.ChallengeAttempt            `json:"challenge_attempts"`
	ExplorationDirections []model.ExplorationDirection        `json:"exploration_directions"`
	ExplorationQuestions  []model.ExplorationQuestion         `json:"exploration_questions"`
	Blueprints            []model.CurriculumBlueprint         `json:"curriculum_blueprints"`
	BlueprintUnits        []model.CurriculumBlueprintUnit     `json:"curriculum_blueprint_units"`
	BlueprintLessons      []model.CurriculumBlueprintLesson   `json:"curriculum_blueprint_lessons"`
	BlueprintRelations    []model.CurriculumBlueprintRelation `json:"curriculum_blueprint_relations"`
	DomainDrafts          []model.DomainInitializationDraft   `json:"domain_initialization_drafts"`
	Projects              []model.Project                     `json:"projects"`
	ProjectTasks          []model.ProjectTask                 `json:"project_tasks"`
	Records               []model.LightweightRecord           `json:"records"`
	InboxItems            []model.InboxItem                   `json:"inbox_items"`
}

func (s *ExportService) Snapshot(ctx context.Context) (*ExportSnapshot, error) {
	snapshot := &ExportSnapshot{ExportVersion: "1", ExportedAt: time.Now().UTC()}
	if err := s.db.WithContext(ctx).Omit("Content", "Cover").Find(&snapshot.ShelfBooks).Error; err != nil {
		return nil, fmt.Errorf("export bookshelf: %w", err)
	}
	var financialRows []model.FinanceTransaction
	if err := s.db.WithContext(ctx).Find(&financialRows).Error; err != nil {
		return nil, err
	}
	snapshot.FinanceTransactions = []repository.FinanceExportRow{}
	for _, row := range financialRows {
		snapshot.FinanceTransactions = append(snapshot.FinanceTransactions, repository.NewFinanceExportRow(row))
	}
	queries := []struct {
		dest interface{}
		name string
	}{
		{&snapshot.LibraryCollections, "library collections"}, {&snapshot.LibrarySections, "library sections"}, {&snapshot.LibraryPages, "library pages"},
		{&snapshot.MonthlyReviews, "monthly reviews"}, {&snapshot.MonthlyReviewFacts, "monthly review facts"},
		{&snapshot.GoalAssetReferences, "goal asset references"},
		{&snapshot.AssetSnapshots, "asset snapshots"},
		{&snapshot.FinanceLedgers, "finance ledgers"}, {&snapshot.FinanceBatches, "finance batches"}, {&snapshot.FinanceChanges, "finance changes"},
		{&snapshot.LifeEvents, "life events"}, {&snapshot.LifeGoals, "life goals"}, {&snapshot.LifeGoalEntries, "life goal entries"},
		{&snapshot.PeriodCycles, "period cycles"}, {&snapshot.PeriodSettings, "period settings"}, {&snapshot.IntimacyLogs, "intimacy logs"}, {&snapshot.SpecialDates, "special dates"},
		{&snapshot.Courses, "courses"}, {&snapshot.Units, "course units"}, {&snapshot.Lessons, "lessons"}, {&snapshot.Relations, "lesson relations"},
		{&snapshot.LearningTurns, "learning turns"}, {&snapshot.Mastery, "mastery records"}, {&snapshot.CognitiveStates, "cognitive states"},
		{&snapshot.CognitiveEvidence, "cognitive evidence"}, {&snapshot.CognitiveEvents, "cognitive events"}, {&snapshot.Misconceptions, "misconceptions"},
		{&snapshot.MisconceptionEvents, "misconception events"}, {&snapshot.Challenges, "challenges"}, {&snapshot.ChallengeAttempts, "challenge attempts"},
		{&snapshot.ExplorationDirections, "exploration directions"}, {&snapshot.ExplorationQuestions, "exploration questions"}, {&snapshot.Blueprints, "blueprints"},
		{&snapshot.BlueprintUnits, "blueprint units"}, {&snapshot.BlueprintLessons, "blueprint lessons"}, {&snapshot.BlueprintRelations, "blueprint relations"},
		{&snapshot.DomainDrafts, "domain initialization drafts"},
		{&snapshot.Projects, "projects"}, {&snapshot.ProjectTasks, "project tasks"}, {&snapshot.InboxItems, "inbox items"}, {&snapshot.Records, "lightweight records"},
	}
	for _, query := range queries {
		if err := s.db.WithContext(ctx).Find(query.dest).Error; err != nil {
			return nil, fmt.Errorf("export %s: %w", query.name, err)
		}
	}
	return snapshot, nil
}

func (s *ExportService) JSON(ctx context.Context) ([]byte, error) {
	snapshot, err := s.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(snapshot, "", "  ")
}

func (s *ExportService) Markdown(ctx context.Context) ([]byte, error) {
	snapshot, err := s.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	var out strings.Builder
	out.WriteString("# LearnOS 数据导出\n\n")
	fmt.Fprintf(&out, "导出时间：%s\n\n", snapshot.ExportedAt.Format(time.RFC3339))
	out.WriteString("本文件由 LearnOS 生成，记录生活档案、长期目标及历史、收集箱、项目任务、课程结构、学习记录、认知状态、误区、挑战和探索问题。\n\n")
	out.WriteString("## 月度生活回顾\n\n")
	out.WriteString("\n## 我的资料库\n\n")
	for _, collection := range snapshot.LibraryCollections {
		fmt.Fprintf(&out, "### %s\n\n%s\n\n", collection.Name, collection.Description)
		for _, page := range snapshot.LibraryPages {
			if page.CollectionID != collection.ID {
				continue
			}
			fmt.Fprintf(&out, "#### %s\n\n%s\n\n", page.Title, page.Body)
			for _, source := range page.Sources {
				fmt.Fprintf(&out, "- %s <%s> %s\n", source.Name, source.URL, source.Note)
			}
		}
	}
	if len(snapshot.ShelfBooks) > 0 {
		out.WriteString("\n## 私人书库\n\n")
		for _, book := range snapshot.ShelfBooks {
			status := map[string]string{"unread": "未读", "reading": "在读", "finished": "已读", "paused": "暂停", "abandoned": "已弃读"}[book.ReadingStatus]
			if book.DeletedAt != nil {
				status += " · 回收站"
			}
			fmt.Fprintf(&out, "### %s\n\n- 作者：%s\n- 状态：%s\n- 文件：%s\n\n", book.Title, book.Authors, status, book.OriginalName)
		}
	}
	for _, review := range snapshot.MonthlyReviews {
		fmt.Fprintf(&out, "### %s\n\n- 值得记住：%s\n- 感受与思考：%s\n- 下月关注：%s\n- 外部笔记：%s\n- 保存：%s\n- 最近修改：%s\n\n", review.Month, review.Memorable, review.Thoughts, review.NextFocus, review.ExternalURL, review.CreatedAt.Format(time.RFC3339), review.UpdatedAt.Format(time.RFC3339))
		for _, facts := range snapshot.MonthlyReviewFacts {
			if facts.ID == review.FactsID {
				fmt.Fprintf(&out, "当时保存的事实摘要（JSON）：\n\n```json\n%s\n```\n\n", facts.FactsJSON)
			}
		}
	}
	out.WriteString("## 资产快照\n\n")
	for _, reference := range snapshot.GoalAssetReferences {
		fmt.Fprintf(&out, "### 财务参考：目标 %d / 快照 %d\n\n- 判断日期：%s\n- 说明：%s\n\n", reference.GoalID, reference.AssetSnapshotID, reference.JudgmentDate, reference.Note)
	}
	for _, row := range snapshot.AssetSnapshots {
		v := assetView(row)
		money := func(n *int64) string {
			if n == nil {
				return "未记录"
			}
			return MoneyExact(*n) + " CNY"
		}
		fmt.Fprintf(&out, "### %s\n\n- 完整范围：%t\n- 银行存款：%s\n- 支付平台：%s\n- 投资资产：%s\n- 其他资产：%s\n- 负债：%s\n- 已填资产合计：%s\n- 已填范围差额：%s\n- 备注：%s\n\n", row.SnapshotDate, v.Complete, money(row.BankMinor), money(row.PlatformMinor), money(row.InvestmentMinor), money(row.OtherMinor), money(row.DebtMinor), money(v.AssetTotal), money(v.NetAsset), row.Note)
	}
	out.WriteString("## 财务档案\n\n")
	for _, row := range snapshot.FinanceTransactions {
		fmt.Fprintf(&out, "- %s · %s · %s %s · %s / %s · 钱迹 ID %s\n", row.Transaction.OccurredAt, row.Transaction.Kind, MoneyExact(row.Transaction.AmountMinor), row.Transaction.Currency, row.Transaction.Category, row.Transaction.Subcategory, row.Transaction.ExternalID)
	}
	out.WriteString("\n详细原始字段及撤销快照见 JSON / SQLite 备份。\n\n")
	out.WriteString("## 收集箱\n\n")
	for _, item := range snapshot.InboxItems {
		fmt.Fprintf(&out, "- %s（%s）\n", item.Content, item.Status)
	}
	out.WriteString("\n")
	out.WriteString("## 生活档案\n\n")
	for _, event := range snapshot.LifeEvents {
		fmt.Fprintf(&out, "### %s · %s\n\n%s\n\n- 事件 ID：%d\n- 里程碑：%t\n- 领域：%s / %s\n- 创建：%s\n- 修改：%s\n", event.OccurredOn, event.Title, event.Description, event.ID, event.Milestone, event.PrimaryDomain, event.SecondaryDomain, event.CreatedAt.Format(time.RFC3339), event.UpdatedAt.Format(time.RFC3339))
		if event.SourceID != nil {
			fmt.Fprintf(&out, "- 来源：%s / %d / %s\n", event.SourceType, *event.SourceID, event.SourceTitle)
		}
		if event.GoalID != nil {
			fmt.Fprintf(&out, "- 目标 ID：%d\n", *event.GoalID)
		}
		if event.ExternalURL != "" {
			fmt.Fprintf(&out, "- 外部链接：%s %s\n", event.LinkName, event.ExternalURL)
		}
		out.WriteString("\n")
	}
	for _, goal := range snapshot.LifeGoals {
		fmt.Fprintf(&out, "### 长期目标：%s\n\n%s\n\n%s\n\n- 目标 ID：%d\n- 状态：%s\n- 领域：%s\n- 创建：%s\n- 修改：%s\n", goal.Title, goal.Why, goal.CurrentNote, goal.ID, goal.Status, goal.Domain, goal.CreatedAt.Format(time.RFC3339), goal.UpdatedAt.Format(time.RFC3339))
		if goal.ProjectID != nil {
			fmt.Fprintf(&out, "- 项目 ID：%d\n", *goal.ProjectID)
		}
		if goal.ExternalURL != "" {
			fmt.Fprintf(&out, "- 外部链接：%s %s\n", goal.LinkName, goal.ExternalURL)
		}
		for _, entry := range snapshot.LifeGoalEntries {
			if entry.GoalID == goal.ID {
				fmt.Fprintf(&out, "- %s：%s", entry.OccurredOn, entry.Content)
				if entry.ToStatus != "" {
					fmt.Fprintf(&out, "（%s → %s）", entry.FromStatus, entry.ToStatus)
				}
				fmt.Fprintf(&out, " %s\n", entry.Reason)
			}
		}
		out.WriteString("\n")
	}
	out.WriteString("## 轻量记录\n\n")
	for _, record := range snapshot.Records {
		fmt.Fprintf(&out, "### 记录 %d\n\n%s\n\n- 创建：%s\n- 修改：%s\n", record.ID, record.Content, record.CreatedAt.Format(time.RFC3339), record.UpdatedAt.Format(time.RFC3339))
		if record.ProjectID != nil {
			fmt.Fprintf(&out, "- 项目 ID：%d\n", *record.ProjectID)
		}
		if record.ExternalURL != "" {
			fmt.Fprintf(&out, "- 外部链接：%s\n", record.ExternalURL)
		}
		if record.ArchivedAt != nil {
			fmt.Fprintf(&out, "- 已归档：%s\n", record.ArchivedAt.Format(time.RFC3339))
		}
		out.WriteString("\n")
	}
	out.WriteString("## 项目看板\n\n")
	for _, project := range snapshot.Projects {
		fmt.Fprintf(&out, "### %s\n\n- 状态：%s\n- 目标：%s\n\n", project.Title, project.Status, project.Description)
		for _, task := range snapshot.ProjectTasks {
			if task.ProjectID == project.ID {
				fmt.Fprintf(&out, "- %s（%s · %s", task.Title, task.Status, task.Priority)
				if task.DueDate != nil {
					fmt.Fprintf(&out, " · 到期 %s", *task.DueDate)
				}
				out.WriteString("）\n")
			}
		}
		out.WriteString("\n")
	}
	out.WriteString("## 课程概览\n\n")
	for _, course := range snapshot.Courses {
		fmt.Fprintf(&out, "### %s\n\n- 状态：%s\n- 进度：%d%%\n- 目标：%s\n\n", course.Name, course.Status, course.Progress, course.Goal)
		out.WriteString("#### Lesson\n\n")
		for _, lesson := range snapshot.Lessons {
			if lesson.CourseID != course.ID {
				continue
			}
			fmt.Fprintf(&out, "- **%s**（ID %d）\n  - 核心问题：%s\n  - 状态：%s\n  - 认知校验：%s\n\n", lesson.Title, lesson.ID, lesson.CoreQuestion, lesson.Status, lesson.GroundingStatus)
		}
	}
	out.WriteString("## 学习记录\n\n")
	for _, turn := range snapshot.LearningTurns {
		fmt.Fprintf(&out, "### %s\n\n- Lesson ID：%d\n- 结果：%s\n- 回答：%s\n- 反馈：%s\n- 时间：%s\n\n", turn.Question, turn.LessonID, turn.Result, turn.UserAnswer, turn.Feedback, turn.CreatedAt.Format(time.RFC3339))
	}
	out.WriteString("## 认知历史\n\n")
	for _, event := range snapshot.CognitiveEvents {
		fmt.Fprintf(&out, "- Lesson %d：%s → %s，%s（%s）\n", event.LessonID, event.FromLevel, event.ToLevel, event.Reason, event.CreatedAt.Format(time.RFC3339))
	}
	out.WriteString("\n## 误区\n\n")
	for _, item := range snapshot.Misconceptions {
		fmt.Fprintf(&out, "- **%s** → %s（状态：%s）\n", item.OriginalUnderstanding, item.CorrectUnderstanding, item.Status)
	}
	out.WriteString("\n## 探索问题\n\n")
	for _, item := range snapshot.ExplorationQuestions {
		fmt.Fprintf(&out, "- %s（%s）\n  - %s\n", item.Question, item.Status, item.WhyThisQuestion)
	}
	out.WriteString("\n## 领域初始化草案\n\n")
	for _, draft := range snapshot.DomainDrafts {
		fmt.Fprintf(&out, "- **%s**（状态：%s，ID：%d）\n", draft.DomainName, draft.Status, draft.ID)
	}
	return []byte(out.String()), nil
}

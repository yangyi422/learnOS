package httpapi

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"learnos/internal/auth"
	"net/http"
	"strings"

	"learnos/internal/config"
	"learnos/internal/middleware"
	"learnos/internal/model"
	"learnos/internal/service"

	"github.com/gin-gonic/gin"
)

func NewRouter(cfg config.Config, handler *Handler, webFS fs.FS, userServices ...*service.UserService) *gin.Engine {
	if cfg.Production() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	// Financial search terms can contain private notes. Never put their query
	// strings into Gin access logs; batch facts provide the financial audit trail.
	normalRecovery := gin.Recovery()
	financeRecovery := gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) { financeError(c, errors.New("finance request failed")); c.Abort() })
	router.Use(gin.LoggerWithConfig(gin.LoggerConfig{Skip: func(c *gin.Context) bool { return privateFinancePath(c.Request.URL.Path) }}), func(c *gin.Context) {
		if privateFinancePath(c.Request.URL.Path) {
			financeRecovery(c)
		} else {
			normalRecovery(c)
		}
	})

	// Keep health checks public so Docker and reverse proxies can probe the app.
	router.GET("/healthz", handler.Health)
	router.GET("/health", handler.Health)
	router.POST("/api/v1/auth/login", handler.Login)

	var userService *service.UserService
	if len(userServices) > 0 {
		userService = userServices[0]
	}

	// Quick capture accepts capture-scoped credentials or the web session.
	if userService != nil {
		router.POST("/api/v1/finance/sync", middleware.TokenOrSession(userService.AuthenticateSession, handler.AuthenticateAPIToken), middleware.RequireScope(model.TokenScopeFinanceSync), handler.financeSync)
		router.GET("/api/v1/finance/widget-summary", middleware.TokenOrSession(userService.AuthenticateSession, handler.AuthenticateAPIToken), middleware.RequireScope(model.TokenScopeFinanceRead), handler.FinanceWidgetSummary)
		capture := router.Group("/api/v1/capture")
		capture.Use(
			middleware.TokenOrSession(userService.AuthenticateSession, handler.AuthenticateAPIToken),
			middleware.RequireScope("capture:inbox"),
		)
		capture.POST("/inbox", handler.CaptureInboxItem)
	}

	if handler.media != nil {
		agent := router.Group("/api/v1/library/media-agent")
		agent.Use(middleware.TokenOrSession(func(context.Context, string) (auth.Principal, error) {
			return auth.Principal{}, errors.New("agent token required")
		}, handler.AuthenticateAPIToken), middleware.RequireScope("media:sync"))
		agent.GET("/status", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"data": gin.H{"ready": true}}) })
		agent.POST("/items", handler.mediaUpsert)
		agent.POST("/mediascraper/items", handler.mediaScraperUpsert)
		if handler.images != nil {
			agent.POST("/covers", handler.UploadLibraryImage)
		}
	}
	if handler.shelf != nil && handler.apiTokens != nil {
		handler.mountShelfOPDS(router, cfg)
	}
	if handler.lifeCalendar != nil && handler.apiTokens != nil {
		router.GET("/api/v1/life/calendar/ical/:token/calendar.ics", handler.ServeLifeCalendarICal)
		router.HEAD("/api/v1/life/calendar/ical/:token/calendar.ics", handler.ServeLifeCalendarICal)
	}
	api := router.Group("/api/v1")
	if cfg.Development() {
		api.Use(middleware.DevelopmentPrincipal())
	} else {
		if userService != nil {
			api.Use(middleware.SessionAuth(userService.AuthenticateSession))
		} else {
			api.Use(middleware.BasicAuth(cfg.Username, cfg.PasswordHash))
		}
	}
	{
		if handler.shelf != nil {
			shelf := api.Group("/library/bookshelf")
			shelf.GET("", handler.shelfList)
			shelf.POST("", handler.shelfUpload)
			shelf.PATCH("/:book", handler.shelfEdit)
			shelf.POST("/:book/:action", handler.shelfRemove)
			shelf.GET("/:book/file", handler.shelfFile)
			shelf.GET("/:book/cover", handler.shelfCover)
		}
		if handler.media != nil {
			api.GET("/library/media", handler.mediaList)
			api.POST("/library/media/batch-delete", handler.mediaBatchDelete)
			api.GET("/library/media/series/:externalID", handler.mediaSeries)
			api.GET("/library/media/series/:externalID/episodes", handler.mediaEpisodes)
		}
		if handler.steamGames != nil {
			games := api.Group("/library/steam-games", middleware.RequireAdmin())
			games.GET("", handler.listSteamGames)
			games.POST("", handler.addSteamGame)
			games.POST("/search", handler.searchSteamGames)
			games.PUT("/configuration", handler.configureSteamGames)
			games.DELETE("/configuration", handler.clearSteamConfiguration)
			games.GET("/:appID", handler.getSteamGame)
			games.PATCH("/:appID", handler.updateSteamGame)
			games.PUT("/:appID/review", handler.updateSteamGameReview)
			games.DELETE("/:appID", handler.deleteSteamGame)
			games.POST("/:appID/sync", handler.syncSteamGame)
			games.PATCH("/:appID/pin", handler.pinSteamAchievement)
		}
		api.POST("/auth/logout", handler.Logout)
		// Scoped credentials: minted and revoked only from an authenticated
		// session, so the browser stays the root of trust.
		api.GET("/api-tokens", handler.ListAPITokens)
		api.POST("/api-tokens", handler.CreateAPIToken)
		api.DELETE("/api-tokens/:id", handler.RevokeAPIToken)
		api.GET("/auth/me", handler.CurrentUser)
		api.GET("/users", middleware.RequireAdmin(), handler.ListUsers)
		api.POST("/users", middleware.RequireAdmin(), handler.CreateUser)
		api.PATCH("/users/:id/status", middleware.RequireAdmin(), handler.SetUserStatus)
		api.GET("/users/:id/courses", middleware.RequireAdmin(), handler.ListUserCourses)
		api.GET("/projects", handler.ListProjects)
		api.POST("/projects", handler.CreateProject)
		api.PATCH("/projects/:id", handler.UpdateProject)
		api.POST("/projects/:id/tasks", handler.CreateProjectTask)
		api.PATCH("/projects/:id/tasks/:taskId", handler.UpdateProjectTask)
		api.DELETE("/projects/:id/tasks/:taskId", handler.DeleteProjectTask)
		api.POST("/tasks/archive", handler.ArchiveTasks)
		api.GET("/tasks", handler.ListTasks)
		api.GET("/tasks/:id", handler.GetTask)
		api.POST("/tasks", handler.CreateTask)
		api.PATCH("/tasks/:id", handler.UpdateTask)
		api.DELETE("/tasks/:id", handler.DeleteTask)
		api.PATCH("/tasks/:id/move", handler.MoveTask)
		api.GET("/projects/today", handler.GetToday)
		api.GET("/workspace/home", handler.GetWorkspaceHome)
		api.GET("/workspace/daily-focus", handler.GetDailyFocus)
		api.PUT("/workspace/daily-focus/:date/:context", handler.PutDailyFocus)
		api.GET("/workspace/recent", handler.GetWorkspaceRecent)
		// Tool state: one opaque document per user and tool (see ToolStateService).
		api.GET("/library-tools/:key/state", handler.GetToolState)
		api.PUT("/library-tools/:key/state", handler.SaveToolState)
		api.GET("/inbox", handler.ListInbox)
		api.POST("/inbox", handler.CreateInboxItem)
		api.PATCH("/inbox/:id", handler.UpdateInboxItem)
		api.POST("/inbox/:id/convert-to-task", handler.ConvertInboxItemToTask)
		api.POST("/inbox/:id/convert-to-record", handler.ConvertInboxItemToRecord)
		api.POST("/library/images", handler.UploadLibraryImage)
		api.GET("/library/images/:image", handler.ReadLibraryImage)
		api.POST("/library/images/cleanup", handler.CleanupLibraryImages)
		api.GET("/library/collections", handler.LibraryCollections)
		api.POST("/library/collections", handler.SaveLibraryCollection)
		api.GET("/library/collections/:collection", handler.LibraryCollection)
		api.PUT("/library/collections/:collection", handler.SaveLibraryCollection)
		api.DELETE("/library/collections/:collection", handler.DeleteLibraryCollection)
		api.GET("/library/collections/:collection/links", handler.LibraryLinks)
		api.GET("/library/collections/:collection/export", handler.ExportLibrary)
		api.POST("/library/collections/:collection/sections", handler.SaveLibrarySection)
		api.PUT("/library/collections/:collection/sections/:section", handler.SaveLibrarySection)
		api.DELETE("/library/collections/:collection/sections/:section", handler.DeleteLibrarySection)
		api.GET("/library/collections/:collection/pages", handler.LibraryPages)
		api.POST("/library/collections/:collection/pages", handler.SaveLibraryPage)
		api.GET("/library/collections/:collection/pages/:page", handler.LibraryPage)
		api.PUT("/library/collections/:collection/pages/:page", handler.SaveLibraryPage)
		api.DELETE("/library/collections/:collection/pages/:page", handler.DeleteLibraryPage)
		api.GET("/life/reviews", handler.MonthlyReviews)
		api.GET("/life/reviews/:month", handler.MonthlyReview)
		api.POST("/life/reviews/:month/preview", handler.PreviewMonthlyReview)
		api.PUT("/life/reviews/:month", handler.SaveMonthlyReview)
		api.GET("/life/reviews/:month/history/:snapshot", handler.MonthlyReviewHistory)
		api.GET("/finance/assets/:id/goals", handler.AssetGoals)
		api.GET("/life/goals/:id/assets", handler.GoalAssets)
		api.POST("/life/goals/:id/assets/:assetId", handler.SaveGoalAsset)
		api.PUT("/life/goals/:id/assets/:assetId", handler.SaveGoalAsset)
		api.DELETE("/life/goals/:id/assets/:assetId", handler.DeleteGoalAsset)
		api.GET("/finance/assets", handler.AssetList)
		api.POST("/finance/assets", handler.AssetSave)
		api.GET("/finance/assets/:id", handler.AssetGet)
		api.PUT("/finance/assets/:id", handler.AssetSave)
		api.DELETE("/finance/assets/:id", handler.AssetDelete)
		api.GET("/value-items", handler.ListValueItems)
		api.POST("/value-items", handler.SaveValueItem)
		api.GET("/value-items/statistics", handler.ValueItemStatistics)
		api.GET("/value-items/:id", handler.GetValueItem)
		api.POST("/value-items/:id/lifecycle", handler.TransitionValueItem)
		api.PUT("/value-items/:id", handler.SaveValueItem)
		api.DELETE("/value-items/:id", handler.DeleteValueItem)
		syncGroup := api.Group("/finance/sync")
		syncGroup.GET("/config", handler.financeSyncConfig)
		syncGroup.PUT("/config", handler.financeSyncConfig)
		syncGroup.GET("/records", handler.financeSyncRecords)
		syncGroup.POST("/records/:id/confirm", handler.financeSyncConfirm)
		syncGroup.POST("/records/:id/ignore", handler.financeSyncIgnore)
		api.GET("/finance/ledgers", handler.FinanceLedgers)
		api.POST("/finance/preview", handler.PreviewFinance)
		api.POST("/finance/batches/:id/import", handler.ImportFinance)
		api.POST("/finance/batches/:id/undo", handler.UndoFinance)
		api.GET("/finance/ledgers/:ledger/summary", handler.FinanceSummary)
		api.GET("/finance/ledgers/:ledger/monthly-budget", handler.FinanceMonthlyBudget)
		api.PUT("/finance/ledgers/:ledger/monthly-budget", handler.SaveFinanceMonthlyBudget)
		api.GET("/finance/ledgers/:ledger/monthly-advice", handler.FinanceMonthlyAdvice)
		api.POST("/finance/ledgers/:ledger/monthly-advice/refresh", handler.RefreshFinanceMonthlyAdvice)
		api.GET("/finance/ledgers/:ledger/transactions", handler.FinanceTransactions)
		api.GET("/finance/ledgers/:ledger/transactions/:id", handler.FinanceTransaction)
api.POST("/finance/ledgers/:ledger/transactions",handler.WriteFinanceTransaction)
api.PUT("/finance/ledgers/:ledger/transactions/:id",handler.WriteFinanceTransaction)
api.DELETE("/finance/ledgers/:ledger/transactions/:id",handler.WriteFinanceTransaction)
		api.GET("/finance/ledgers/:ledger/batches", handler.FinanceBatches)
		if userService == nil {
			api.GET("/finance/widget-summary", handler.FinanceWidgetSummary)
		}
		api.GET("/life/events", handler.ListLifeEvents)
		if handler.lifeCalendar != nil {
			cal := api.Group("/life/calendar")
			cal.GET("", handler.GetLifeCalendarMonth)
			cal.GET("/reminders", handler.GetLifeCalendarReminders)
			cal.PUT("/settings", handler.UpdateLifeCalendarSetting)
			cal.POST("/periods", handler.RecordPeriodCycle)
			cal.PUT("/periods/:id", handler.UpdatePeriodCycle)
			cal.DELETE("/periods/:id", handler.DeletePeriodCycle)
			cal.POST("/intimacy", handler.RecordIntimacyLog)
			cal.DELETE("/intimacy/:date", handler.DeleteIntimacyLog)
			cal.POST("/dates", handler.CreateSpecialDate)
			cal.PUT("/dates/:id", handler.UpdateSpecialDate)
			cal.DELETE("/dates/:id", handler.DeleteSpecialDate)
		}
		api.POST("/life/events", handler.CreateLifeEvent)
		api.GET("/life/events/:id", handler.GetLifeEvent)
		api.PUT("/life/events/:id", handler.UpdateLifeEvent)
		api.DELETE("/life/events/:id", handler.DeleteLifeEvent)
		api.GET("/life/goals", handler.ListLifeGoals)
		api.POST("/life/goals", handler.CreateLifeGoal)
		api.GET("/life/goals/:id", handler.GetLifeGoal)
		api.PUT("/life/goals/:id", handler.UpdateLifeGoal)
		api.POST("/life/goals/:id/entries", handler.AddLifeGoalEntry)
		api.PUT("/life/goals/:id/entries/:entryId", handler.UpdateLifeGoalEntry)
		api.DELETE("/life/goals/:id/entries/:entryId", handler.DeleteLifeGoalEntry)
		api.GET("/life/sources/:type/:id", handler.GetLifeSource)
		api.POST("/courses/:id/graduate", handler.GraduateCourse)
		api.POST("/inbox/:id/convert-to-life-event", handler.ConvertInboxToLifeEvent)
		api.GET("/records", handler.ListRecords)
		api.GET("/records/:id", handler.GetRecord)
		api.POST("/records", handler.CreateRecord)
		api.PUT("/records/:id", handler.UpdateRecord)
		api.POST("/records/:id/archive", handler.ArchiveRecord)
		api.DELETE("/records/:id", handler.DeleteRecord)
		api.POST("/inbox/:id/archive", handler.ArchiveInboxItem)
		api.DELETE("/inbox/:id", handler.DeleteInboxItem)
		api.GET("/courses", handler.ListCourses)
		api.DELETE("/courses/:id", handler.DeleteCourse)
		api.POST("/domains/drafts", handler.CreateDomainDraft)
		api.GET("/domains/drafts/:draftId", handler.GetDomainDraft)
		api.POST("/domains/drafts/:draftId/regenerate-skeleton", handler.RegenerateDomainSkeleton)
		api.POST("/domains/drafts/:draftId/expand-starter", handler.ExpandDomainStarter)
		api.POST("/domains/drafts/:draftId/generate-initial-world", handler.GenerateDomainInitialWorld)
		api.POST("/domains/drafts/:draftId/apply", handler.ApplyDomainDraft)
		api.GET("/courses/:id/current-lesson", handler.GetCurrentLesson)
		api.GET("/courses/:id/lessons/:lessonId/conversation", handler.GetConversation)
		api.POST("/courses/:id/lessons/:lessonId/conversation", handler.Converse)
		api.POST("/courses/:id/lessons/:lessonId/advance", handler.AdvanceConversation)
		api.POST("/courses/:id/lessons/:lessonId/conversation/:turn_id/retry", handler.RetryConversation)
		api.POST("/courses/:id/current-lesson", handler.SetCurrentLesson)
		api.GET("/courses/:id/next-lesson", handler.GetNextLesson)
		api.GET("/courses/:id/lessons/:lessonId/learning", handler.GetLessonForLearning)
		api.POST("/courses/:id/answers", handler.SubmitAnswer)
		api.POST("/courses/:id/lessons/:lessonId/answers", handler.SubmitLessonAnswer)
		api.GET("/courses/:id/learning-turns", handler.ListLearningTurns)
		api.GET("/courses/:id/knowledge-graph", handler.GetKnowledgeGraph)
		api.GET("/courses/:id/lessons/:lessonId/relations", handler.GetLessonRelations)
		api.GET("/courses/:id/cognitive-states", handler.GetCourseCognitiveStates)
		api.GET("/courses/:id/lessons/:lessonId/cognitive-state", handler.GetLessonCognitiveState)
		api.POST("/courses/:id/lessons/:lessonId/challenges", handler.CreateChallenge)
		api.POST("/courses/:id/challenges/:challengeId/answers", handler.AnswerChallenge)
		api.GET("/courses/:id/misconception-network", handler.GetMisconceptionNetwork)
		api.GET("/courses/:id/lessons/:lessonId/misconceptions", handler.ListLessonMisconceptions)
		api.POST("/courses/:id/misconceptions/:misconceptionId/review", handler.ReviewMisconception)
		api.GET("/exploration/radar", handler.GetExplorationRadar)
		api.POST("/exploration/unfamiliar", handler.FindUnfamiliarKnowledge)
		api.POST("/exploration/directions/:directionId/save", handler.SaveExplorationDirection)
		api.POST("/exploration/directions/:directionId/dismiss", handler.DismissExplorationDirection)
		api.POST("/exploration/directions/:directionId/open", handler.OpenExplorationDirection)
		api.POST("/exploration/directions/:directionId/questions", handler.AddExplorationQuestion)
		api.POST("/exploration/directions/:directionId/questions/undo", handler.UndoExplorationQuestion)
		api.GET("/exploration/questions", handler.ListExplorationQuestions)
		api.POST("/exploration/questions/:questionId/start", handler.StartExplorationQuestion)
		api.POST("/exploration/questions/:questionId/later", handler.LaterExplorationQuestion)
		api.POST("/exploration/questions/:questionId/resolve", handler.ResolveExplorationQuestion)
		api.POST("/exploration/questions/:questionId/reopen", handler.ReopenExplorationQuestion)
		api.POST("/exploration/questions/:questionId/priority", handler.SetExplorationQuestionPriority)
		api.POST("/exploration/questions/:questionId/archive", handler.ArchiveExplorationQuestion)
		api.GET("/exploration/history", handler.GetExplorationHistory)
		api.GET("/courses/:id/curriculum", handler.GetCurriculum)
		api.GET("/courses/:id/curriculum/coverage", handler.GetCurriculumCoverage)
		api.POST("/courses/:id/curriculum/units/:blueprintUnitId/expand", handler.ExpandBlueprintUnit)
		api.POST("/courses/:id/curriculum/drafts", handler.CreateCurriculumDraft)
		api.GET("/courses/:id/curriculum/drafts", handler.ListCurriculumDrafts)
		api.GET("/courses/:id/curriculum/drafts/:draftId", handler.GetCurriculumDraft)
		api.POST("/courses/:id/curriculum/drafts/:draftId/apply", handler.ApplyCurriculumDraft)
		api.POST("/courses/:id/curriculum/drafts/:draftId/reject", handler.RejectCurriculumDraft)
		system := api.Group("/system", middleware.RequireAdmin())
		system.POST("/backups", handler.CreateBackup)
		system.GET("/backups", handler.ListBackups)
		system.GET("/backups/:name/download", handler.DownloadBackup)
		system.POST("/backups/restore", handler.RequestBackupRestore)
		system.POST("/export", handler.ExportData)
		system.GET("/diagnostics", handler.GetDiagnostics)
		system.GET("/consistency", handler.GetConsistency)
		system.GET("/ai-config", handler.GetAIConfiguration)
		system.PATCH("/ai-config", handler.UpdateAIConfiguration)
		system.POST("/ai-config/test", handler.TestAIConnection)
	}

	fileServer := http.FileServer(http.FS(webFS))
	router.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}

		path := strings.TrimPrefix(c.Request.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(webFS, path); err != nil {
			// Serve the SPA entry through the directory root. Passing
			// /index.html to http.FileServer makes it redirect to ./; on a
			// history-mode route that relative redirect points back to the
			// deep link and loops forever on browser refresh.
			c.Request.URL.Path = "/"
		}
		fileServer.ServeHTTP(c.Writer, c.Request)
	})

	return router
}

func privateFinancePath(path string) bool {
	return strings.HasPrefix(path, "/api/v1/life/calendar") || strings.HasPrefix(path, "/api/v1/value-items") || strings.HasPrefix(path, "/api/v1/library") || strings.HasPrefix(path, "/api/v1/life/reviews") || strings.HasPrefix(path, "/api/v1/finance/") || (strings.HasPrefix(path, "/api/v1/life/goals/") && strings.Contains(path, "/assets"))
}

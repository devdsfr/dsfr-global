// Package router assembles all HTTP routes.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/dsfr-global/backend/internal/config"
	"github.com/dsfr-global/backend/internal/infrastructure/security"
	"github.com/dsfr-global/backend/internal/interfaces/http/handlers"
	"github.com/dsfr-global/backend/internal/interfaces/http/middleware"
)

// New builds the Gin engine with all routes and middlewares.
func New(cfg *config.Config, tokens *security.TokenManager,
	authHandler *handlers.AuthHandler, practiceHandler *handlers.PracticeHandler) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.RateLimit(cfg.RateLimitPerMinute))
	r.Use(middleware.Lang())

	r.GET("/healthz", handlers.Health)

	v1 := r.Group("/api/v1")
	{
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/refresh", authHandler.Refresh)
			authGroup.POST("/logout", authHandler.Logout)
			authGroup.POST("/forgot-password", authHandler.ForgotPassword)
			authGroup.POST("/reset-password", authHandler.ResetPassword)
		}

		protected := v1.Group("")
		protected.Use(middleware.RequireAuth(tokens))
		{
			protected.GET("/me", authHandler.Me)

			protected.GET("/resume", practiceHandler.GetResume)
			protected.PUT("/resume", practiceHandler.PutResume)
			protected.GET("/jobs", practiceHandler.ListJobs)
			protected.POST("/jobs", practiceHandler.CreateJob)
			protected.PUT("/jobs/:id", practiceHandler.UpdateJob)
			protected.DELETE("/jobs/:id", practiceHandler.DeleteJob)
			protected.POST("/jobs/:id/activate", practiceHandler.ActivateJob)
			protected.PUT("/jobs/:id/resume", practiceHandler.SaveJobResume)
			protected.DELETE("/jobs/:id/resume", practiceHandler.ClearJobResume)
			protected.GET("/scores", practiceHandler.Scores)
			protected.GET("/scores/topics", practiceHandler.TopicBreakdown)
			protected.GET("/interview/topics", practiceHandler.Topics)
			protected.POST("/interview/generate", practiceHandler.GenerateInterview)
			protected.GET("/interview/latest", practiceHandler.LatestInterview)
			protected.POST("/interview/evaluate", practiceHandler.EvaluateAnswer)
			protected.POST("/interview/score-session", practiceHandler.ScoreSession)
			protected.GET("/sessions", practiceHandler.ListSessions)
			protected.POST("/tailor/extract", practiceHandler.ExtractDocument)
			protected.POST("/tailor/analyze", practiceHandler.AnalyzeMatch)
			protected.POST("/tailor", practiceHandler.TailorResume)
			protected.GET("/tailor", practiceHandler.ListTailorings)
			protected.POST("/prep/generate", practiceHandler.GeneratePrepPack)
			protected.GET("/prep/:jobId", practiceHandler.LatestPrepPack)
			protected.POST("/debrief", practiceHandler.CreateDebrief)
			protected.GET("/debrief", practiceHandler.ListDebriefs)
			protected.POST("/gap/generate", practiceHandler.GenerateGap)
			protected.GET("/gap/:jobId", practiceHandler.LatestGap)
			protected.GET("/journey", practiceHandler.Journey)

			protected.GET("/daily/teams", practiceHandler.DailyTeams)
			protected.PUT("/daily/teams", practiceHandler.SaveDailyTeams)
			protected.GET("/daily/history", practiceHandler.DailyHistory)
			protected.GET("/daily/days/:day", practiceHandler.DailyDay)
			protected.PUT("/daily/days/:day/notes", practiceHandler.SaveDailyNotes)
			protected.POST("/daily/days/:day/prepare", practiceHandler.PrepareDaily)

			protected.GET("/resume-talk", practiceHandler.ResumeTalk)
			protected.POST("/resume-talk/generate", practiceHandler.GenerateResumeTalk)
			protected.POST("/resume-talk/pitch", practiceHandler.PitchForJob)
			protected.POST("/resume-talk/items", practiceHandler.CreateResumeItem)

			protected.PUT("/speaking/items/:id", practiceHandler.UpdateSpeechItem)
			protected.DELETE("/speaking/items/:id", practiceHandler.DeleteSpeechItem)
			protected.POST("/speaking/items/:id/rewrite", practiceHandler.RewriteSpeechItem)
			protected.GET("/speaking/items/:id/attempts", practiceHandler.ListSpeechAttempts)
			protected.POST("/speaking/items/:id/attempts", practiceHandler.RecordSpeechAttempt)
			protected.POST("/speaking/attempts/:id/correct", practiceHandler.CorrectSpeechAttempt)
			protected.GET("/speaking/stats", practiceHandler.SpeechStats)

			protected.GET("/progression", practiceHandler.Progression)
			protected.GET("/progression/:module", practiceHandler.ModuleProgression)
			protected.PUT("/progression/:module/level", practiceHandler.SetModuleLevel)
			protected.GET("/progression/:module/history", practiceHandler.FlowHistory)
			protected.GET("/job-source/search", practiceHandler.SearchJobs)
			protected.POST("/job-source/import", practiceHandler.ImportSourceJob)
			protected.GET("/job-source/settings", practiceHandler.GetJobSourceSettings)
			protected.PUT("/job-source/settings", practiceHandler.PutJobSourceSettings)
			protected.DELETE("/job-source/settings", practiceHandler.DeleteJobSourceSettings)
			protected.GET("/progress", practiceHandler.Progress)
			protected.GET("/progress/reports/:id", practiceHandler.ProgressReport)
			protected.POST("/progress/reports/:id/corrections", practiceHandler.GenerateReportCorrections)
			protected.GET("/coach/messages", practiceHandler.CoachHistory)
			protected.POST("/coach/messages", practiceHandler.AskCoach)
			protected.DELETE("/coach/messages", practiceHandler.ClearCoach)
			protected.GET("/ai-settings", practiceHandler.GetAISettings)
			protected.PUT("/ai-settings", practiceHandler.PutAISettings)
			protected.POST("/ai-settings/test", practiceHandler.TestAI)
		}
	}
	return r
}

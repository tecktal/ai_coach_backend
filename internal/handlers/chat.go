package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/worldbank/ai-coach/backend/internal/middleware"
	"github.com/worldbank/ai-coach/backend/internal/models"
	"github.com/worldbank/ai-coach/backend/internal/repository"
	"github.com/worldbank/ai-coach/backend/internal/services/gemini"
)

type ChatHandler struct {
	repo   *repository.Repository
	gemini *gemini.GeminiService
}

func NewChatHandler(repo *repository.Repository, geminiSvc *gemini.GeminiService) *ChatHandler {
	return &ChatHandler{
		repo:   repo,
		gemini: geminiSvc,
	}
}

func (h *ChatHandler) CreateSession(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Unauthorized"})
		return
	}

	var req struct {
		AnalysisID *uuid.UUID `json:"analysis_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	// If analysis ID provided, verify ownership
	if req.AnalysisID != nil {
		analysis, err := h.repo.GetAnalysisByID(c.Request.Context(), *req.AnalysisID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: fmt.Sprintf("Failed to get analysis: %v", err)})
			return
		}
		if analysis == nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Analysis not found"})
			return
		}

		// Verify ownership through recording
		recording, err := h.repo.GetRecordingByID(c.Request.Context(), analysis.RecordingID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: fmt.Sprintf("Failed to check recording ownership: %v", err)})
			return
		}
		if recording == nil || recording.UserID != userID {
			c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "Access denied to this analysis"})
			return
		}
	}

	session := &models.ChatSession{
		UserID:     userID,
		AnalysisID: req.AnalysisID,
	}

	if err := h.repo.CreateChatSession(c.Request.Context(), session); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: fmt.Sprintf("Failed to create chat session: %v", err)})
		return
	}

	c.JSON(http.StatusCreated, session)
}

func (h *ChatHandler) GetSession(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Unauthorized"})
		return
	}

	sessionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid session ID"})
		return
	}

	session, err := h.repo.GetChatSessionByID(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to get session"})
		return
	}
	if session == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Session not found"})
		return
	}

	// Verify ownership
	if session.UserID != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "Access denied"})
		return
	}

	// Get messages
	messages, err := h.repo.GetChatMessagesBySessionID(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to get messages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session":  session,
		"messages": messages,
	})
}

func (h *ChatHandler) ListSessions(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Unauthorized"})
		return
	}

	fmt.Printf("DEBUG: ListSessions called by user: %s\n", userID)

	sessions, err := h.repo.GetChatSessionsByUserID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: fmt.Sprintf("Failed to list sessions: %v", err)})
		return
	}

	fmt.Printf("DEBUG: Found %d sessions for user %s\n", len(sessions), userID)
	for i, s := range sessions {
		fmt.Printf("DEBUG: Session %d: ID=%s, UserID=%s, LessonTitle=%v\n", i, s.ID, s.UserID, s.LessonTitle)
	}

	c.JSON(http.StatusOK, sessions)
}

// DeleteSession deletes a chat session
func (h *ChatHandler) DeleteSession(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Unauthorized"})
		return
	}

	sessionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid session ID"})
		return
	}

	// Verify ownership
	session, err := h.repo.GetChatSessionByID(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to get session"})
		return
	}
	if session == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Session not found"})
		return
	}
	if session.UserID != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "Access denied"})
		return
	}

	// Delete the session
	fmt.Printf("Deleting chat session: %s\n", sessionID)
	if err := h.repo.DeleteChatSession(c.Request.Context(), sessionID); err != nil {
		fmt.Printf("Failed to delete session: %v\n", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to delete session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Session deleted successfully"})
}

func (h *ChatHandler) SendMessage(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Unauthorized"})
		return
	}

	sessionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid session ID"})
		return
	}

	var req models.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	// Get session
	session, err := h.repo.GetChatSessionByID(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to get session"})
		return
	}
	if session == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Session not found"})
		return
	}

	// Verify ownership
	if session.UserID != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "Access denied"})
		return
	}

	// Save user message
	userMessage := &models.ChatMessage{
		SessionID: sessionID,
		Role:      "user",
		Content:   req.Content,
	}
	if err := h.repo.CreateChatMessage(c.Request.Context(), userMessage); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to save message"})
		return
	}

	// Get conversation history
	messages, err := h.repo.GetChatMessagesBySessionID(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to get history"})
		return
	}

	// Build conversation history for Gemini
	var history []map[string]string
	for _, msg := range messages {
		history = append(history, map[string]string{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}

	// Build analysis context
	analysisContext := "No specific lesson analysis available for this session. Ask general teaching questions."
	if session.AnalysisID != nil {
		analysis, err := h.repo.GetAnalysisByID(c.Request.Context(), *session.AnalysisID)
		if err == nil && analysis != nil {
			// Fetch recording details for context (Subject/Grade)
			rec, _ := h.repo.GetRecordingByID(c.Request.Context(), analysis.RecordingID)
			subject := "Unknown Subject"
			grade := "Unknown Grade"
			if rec != nil {
				if rec.Subject != nil {
					subject = *rec.Subject
				}
				if rec.GradeLevel != nil {
					grade = *rec.GradeLevel
				}
			}

			analysisContext = fmt.Sprintf(`CONTEXT: The user is asking about a specific lesson they taught.
Lesson Details: %s - %s
Overall Score: %.1f/5
Summary: %s

DETAILED TEACHING FEEDBACK:
Strengths: %s
Improvements: %s
Recommendations: %s
`, subject, grade, ptrFloat(analysis.OverallScore), ptrStr(analysis.Summary), analysis.Strengths, analysis.AreasForImprovement, analysis.Recommendations)
		}
	}

	// Generate response
	response, err := h.gemini.GetCoachingResponse(c.Request.Context(), history, analysisContext)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to generate response"})
		return
	}

	// Save assistant message
	assistantMessage := &models.ChatMessage{
		SessionID: sessionID,
		Role:      "assistant",
		Content:   response,
	}
	if err := h.repo.CreateChatMessage(c.Request.Context(), assistantMessage); err != nil {
		// Log error but return success since the user got the answer
		fmt.Printf("Failed to save assistant message: %v\n", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"response": response,
		"message":  assistantMessage,
	})
}

// StreamMessage handles streaming chat responses via SSE
func (h *ChatHandler) StreamMessage(c *gin.Context) {
	// 1. Setup SSE headers
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")

	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Unauthorized"})
		return
	}

	sessionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid session ID"})
		return
	}

	var req models.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	// Get session
	session, err := h.repo.GetChatSessionByID(c.Request.Context(), sessionID)
	if err != nil || session == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Session not found"})
		return
	}

	if session.UserID != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "Access denied"})
		return
	}

	// Save user message first
	userMessage := &models.ChatMessage{
		SessionID: sessionID,
		Role:      "user",
		Content:   req.Content,
	}
	if err := h.repo.CreateChatMessage(c.Request.Context(), userMessage); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to save message"})
		return
	}

	// Get history
	messages, _ := h.repo.GetChatMessagesBySessionID(c.Request.Context(), sessionID)
	var history []map[string]string
	for _, msg := range messages {
		history = append(history, map[string]string{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}

	// Build context (same as SendMessage)
	analysisContext := "No specific lesson analysis available."
	if session.AnalysisID != nil {
		analysis, err := h.repo.GetAnalysisByID(c.Request.Context(), *session.AnalysisID)
		if err == nil && analysis != nil {
			rec, _ := h.repo.GetRecordingByID(c.Request.Context(), analysis.RecordingID)
			subject := "Unknown"
			grade := "Unknown"
			if rec != nil {
				if rec.Subject != nil {
					subject = *rec.Subject
				}
				if rec.GradeLevel != nil {
					grade = *rec.GradeLevel
				}
			}

			// simplified context building
			analysisContext = fmt.Sprintf("Lesson: %s - %s. Score: %.1f. Summary: %s",
				subject, grade, *analysis.OverallScore, *analysis.Summary)
		}
	}

	// Start stream
	fullResponse := ""

	err = h.gemini.GetCoachingResponseStream(c.Request.Context(), history, analysisContext, func(chunk string) error {
		fullResponse += chunk
		c.SSEvent("message", chunk)
		c.Writer.Flush()
		return nil
	})

	if err != nil {
		fmt.Printf("Streaming error: %v\n", err)
		c.SSEvent("error", "Failed to generate response")
		return
	}

	// Save assistant message when done
	assistantMessage := &models.ChatMessage{
		SessionID: sessionID,
		Role:      "assistant",
		Content:   fullResponse,
	}
	h.repo.CreateChatMessage(context.Background(), assistantMessage)

	// Send done event
	c.SSEvent("done", "Stream finished")
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ptrFloat(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

func ptrInt(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

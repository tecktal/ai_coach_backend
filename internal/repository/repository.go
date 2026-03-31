package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/worldbank/ai-coach/backend/internal/models"
)

type Repository struct {
	db interface {
		QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
		QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
		ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	}
}

func NewRepository(db interface {
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}) *Repository {
	return &Repository{db: db}
}

// User operations

func (r *Repository) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (username, email, password_hash, first_name, last_name, school_name, country, language_preference)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRowContext(ctx, query,
		user.Username, user.Email, user.PasswordHash, user.FirstName, user.LastName,
		user.SchoolName, user.Country, user.LanguagePreference,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, first_name, last_name, role, school_name, country, 
		       language_preference, email_verified, created_at, updated_at
		FROM users WHERE username = $1
	`
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName,
		&user.Role, &user.SchoolName, &user.Country, &user.LanguagePreference,
		&user.EmailVerified, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, first_name, last_name, role, school_name, country, 
		       language_preference, email_verified, created_at, updated_at
		FROM users WHERE email = $1
	`
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName,
		&user.Role, &user.SchoolName, &user.Country, &user.LanguagePreference,
		&user.EmailVerified, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *Repository) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, first_name, last_name, role, school_name, country, 
		       language_preference, email_verified, created_at, updated_at
		FROM users WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName,
		&user.Role, &user.SchoolName, &user.Country, &user.LanguagePreference,
		&user.EmailVerified, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *Repository) UpdateUser(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users 
		SET first_name = $1, last_name = $2, school_name = $3, country = $4, 
		    language_preference = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
	`
	_, err := r.db.ExecContext(ctx, query,
		user.FirstName, user.LastName, user.SchoolName, user.Country,
		user.LanguagePreference, user.ID,
	)
	return err
}

func (r *Repository) SetEmailVerificationCode(ctx context.Context, email, code string, expiresAt time.Time) error {
	query := `
		UPDATE users 
		SET email_verification_code = $1, email_verification_code_expires_at = $2, updated_at = CURRENT_TIMESTAMP
		WHERE email = $3
	`
	_, err := r.db.ExecContext(ctx, query, code, expiresAt, email)
	return err
}

func (r *Repository) VerifyEmail(ctx context.Context, email, code string) error {
	query := `
		UPDATE users 
		SET email_verified = TRUE, email_verification_code = NULL, email_verification_code_expires_at = NULL, updated_at = CURRENT_TIMESTAMP
		WHERE email = $1 AND email_verification_code = $2 AND email_verification_code_expires_at > NOW()
	`
	result, err := r.db.ExecContext(ctx, query, email, code)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows // Code invalid or expired
	}

	return nil
}

func (r *Repository) SetPasswordResetToken(ctx context.Context, email, token string, expiresAt time.Time) error {
	query := `
		UPDATE users 
		SET password_reset_token = $1, password_reset_token_expires_at = $2, updated_at = CURRENT_TIMESTAMP
		WHERE email = $3
	`
	_, err := r.db.ExecContext(ctx, query, token, expiresAt, email)
	return err
}

func (r *Repository) GetUserByResetToken(ctx context.Context, token string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, first_name, last_name, role, school_name, country, 
		       language_preference, email_verified, created_at, updated_at
		FROM users 
		WHERE password_reset_token = $1 AND password_reset_token_expires_at > NOW()
	`
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName,
		&user.Role, &user.SchoolName, &user.Country, &user.LanguagePreference,
		&user.EmailVerified, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *Repository) UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	query := `
		UPDATE users 
		SET password_hash = $1, password_reset_token = NULL, password_reset_token_expires_at = NULL, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	_, err := r.db.ExecContext(ctx, query, passwordHash, userID)
	return err
}

// Recording operations

func (r *Repository) CreateRecording(ctx context.Context, recording *models.Recording) error {
	query := `
		INSERT INTO recordings (user_id, title, description, file_url, file_size_bytes, duration_seconds,
		                        recording_type, subject, grade_level, language, status, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRowContext(ctx, query,
		recording.UserID, recording.Title, recording.Description, recording.FileURL,
		recording.FileSizeBytes, recording.DurationSeconds, recording.RecordingType,
		recording.Subject, recording.GradeLevel, recording.Language, recording.Status,
		recording.RecordedAt,
	).Scan(&recording.ID, &recording.CreatedAt, &recording.UpdatedAt)
}

func (r *Repository) GetRecordingByID(ctx context.Context, id uuid.UUID) (*models.Recording, error) {
	recording := &models.Recording{}
	query := `
		SELECT id, user_id, title, description, file_url, file_size_bytes, duration_seconds,
		       recording_type, subject, grade_level, language, status, failure_reason, error_message, 
		       recorded_at, created_at, updated_at
		FROM recordings WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&recording.ID, &recording.UserID, &recording.Title, &recording.Description,
		&recording.FileURL, &recording.FileSizeBytes, &recording.DurationSeconds,
		&recording.RecordingType, &recording.Subject, &recording.GradeLevel,
		&recording.Language, &recording.Status, &recording.FailureReason, &recording.ErrorMessage,
		&recording.RecordedAt, &recording.CreatedAt, &recording.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return recording, err
}

func (r *Repository) GetRecordingsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Recording, error) {
	query := `
		SELECT id, user_id, title, description, file_url, file_size_bytes, duration_seconds,
		       recording_type, subject, grade_level, language, status, failure_reason, error_message,
		       recorded_at, created_at, updated_at
		FROM recordings 
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recordings []*models.Recording
	for rows.Next() {
		recording := &models.Recording{}
		err := rows.Scan(
			&recording.ID, &recording.UserID, &recording.Title, &recording.Description,
			&recording.FileURL, &recording.FileSizeBytes, &recording.DurationSeconds,
			&recording.RecordingType, &recording.Subject, &recording.GradeLevel,
			&recording.Language, &recording.Status, &recording.FailureReason, &recording.ErrorMessage,
			&recording.RecordedAt, &recording.CreatedAt, &recording.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		recordings = append(recordings, recording)
	}
	return recordings, rows.Err()
}

func (r *Repository) UpdateRecordingStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE recordings SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, status, id)
	return err
}

func (r *Repository) UpdateRecordingStatusWithFailure(ctx context.Context, id uuid.UUID, status string, failureReason string, errorMessage string) error {
	query := `
		UPDATE recordings 
		SET status = $1, failure_reason = $2, error_message = $3, updated_at = CURRENT_TIMESTAMP 
		WHERE id = $4
	`
	_, err := r.db.ExecContext(ctx, query, status, failureReason, errorMessage, id)
	return err
}

func (r *Repository) DeleteRecording(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM recordings WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *Repository) GetRecordingCountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM recordings WHERE user_id = $1`
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&count)
	return count, err
}

// Transcription operations

func (r *Repository) CreateTranscription(ctx context.Context, transcription *models.Transcription) error {
	query := `
		INSERT INTO transcriptions (recording_id, full_text, segments, word_count, confidence_score, language_detected)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	return r.db.QueryRowContext(ctx, query,
		transcription.RecordingID, transcription.FullText, transcription.Segments,
		transcription.WordCount, transcription.ConfidenceScore, transcription.LanguageDetected,
	).Scan(&transcription.ID, &transcription.CreatedAt)
}

func (r *Repository) GetTranscriptionByID(ctx context.Context, id uuid.UUID) (*models.Transcription, error) {
	transcription := &models.Transcription{}
	query := `
		SELECT id, recording_id, full_text, segments, word_count, confidence_score, language_detected, created_at
		FROM transcriptions WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&transcription.ID, &transcription.RecordingID, &transcription.FullText, &transcription.Segments,
		&transcription.WordCount, &transcription.ConfidenceScore, &transcription.LanguageDetected,
		&transcription.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return transcription, err
}

// Analysis operations

func (r *Repository) CreateAnalysis(ctx context.Context, analysis *models.Analysis) error {
	query := `
		INSERT INTO analyses (
			recording_id, transcription_id, time_on_learning, science_of_learning,
			supportive_environment_score, supportive_environment_behaviors,
			positive_expectations_score, positive_expectations_behaviors,
			lesson_facilitation_score, lesson_facilitation_behaviors,
			checks_understanding_score, checks_understanding_behaviors,
			feedback_score, feedback_behaviors,
			critical_thinking_score, critical_thinking_behaviors,
			autonomy_score, autonomy_behaviors,
			perseverance_score, perseverance_behaviors,
			social_collaborative_score, social_collaborative_behaviors,
			overall_score, summary, strengths, areas_for_improvement, recommendations,
			ai_model_used, confidence_score, processing_time_ms
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21,
			$22, $23, $24, $25, $26, $27, $28, $29, $30
		)
		RETURNING id, created_at
	`
	return r.db.QueryRowContext(ctx, query,
		analysis.RecordingID, analysis.TranscriptionID, analysis.TimeOnLearning, analysis.ScienceOfLearning,
		analysis.SupportiveEnvironmentScore, analysis.SupportiveEnvironmentBehaviors,
		analysis.PositiveExpectationsScore, analysis.PositiveExpectationsBehaviors,
		analysis.LessonFacilitationScore, analysis.LessonFacilitationBehaviors,
		analysis.ChecksUnderstandingScore, analysis.ChecksUnderstandingBehaviors,
		analysis.FeedbackScore, analysis.FeedbackBehaviors,
		analysis.CriticalThinkingScore, analysis.CriticalThinkingBehaviors,
		analysis.AutonomyScore, analysis.AutonomyBehaviors,
		analysis.PerseveranceScore, analysis.PerseveranceBehaviors,
		analysis.SocialCollaborativeScore, analysis.SocialCollaborativeBehaviors,
		analysis.OverallScore, analysis.Summary, analysis.Strengths,
		analysis.AreasForImprovement, analysis.Recommendations,
		analysis.AIModelUsed, analysis.ConfidenceScore, analysis.ProcessingTimeMs,
	).Scan(&analysis.ID, &analysis.CreatedAt)
}

func (r *Repository) GetAnalysisByID(ctx context.Context, id uuid.UUID) (*models.Analysis, error) {
	analysis := &models.Analysis{}
	query := `
		SELECT id, recording_id, transcription_id, time_on_learning, science_of_learning,
		       supportive_environment_score, supportive_environment_behaviors,
		       positive_expectations_score, positive_expectations_behaviors,
		       lesson_facilitation_score, lesson_facilitation_behaviors,
		       checks_understanding_score, checks_understanding_behaviors,
		       feedback_score, feedback_behaviors,
		       critical_thinking_score, critical_thinking_behaviors,
		       autonomy_score, autonomy_behaviors,
		       perseverance_score, perseverance_behaviors,
		       social_collaborative_score, social_collaborative_behaviors,
		       overall_score, summary, strengths, areas_for_improvement, recommendations,
		       ai_model_used, confidence_score, processing_time_ms, created_at
		FROM analyses WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&analysis.ID, &analysis.RecordingID, &analysis.TranscriptionID, &analysis.TimeOnLearning, &analysis.ScienceOfLearning,
		&analysis.SupportiveEnvironmentScore, &analysis.SupportiveEnvironmentBehaviors,
		&analysis.PositiveExpectationsScore, &analysis.PositiveExpectationsBehaviors,
		&analysis.LessonFacilitationScore, &analysis.LessonFacilitationBehaviors,
		&analysis.ChecksUnderstandingScore, &analysis.ChecksUnderstandingBehaviors,
		&analysis.FeedbackScore, &analysis.FeedbackBehaviors,
		&analysis.CriticalThinkingScore, &analysis.CriticalThinkingBehaviors,
		&analysis.AutonomyScore, &analysis.AutonomyBehaviors,
		&analysis.PerseveranceScore, &analysis.PerseveranceBehaviors,
		&analysis.SocialCollaborativeScore, &analysis.SocialCollaborativeBehaviors,
		&analysis.OverallScore, &analysis.Summary, &analysis.Strengths,
		&analysis.AreasForImprovement, &analysis.Recommendations,
		&analysis.AIModelUsed, &analysis.ConfidenceScore, &analysis.ProcessingTimeMs,
		&analysis.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return analysis, err
}

func (r *Repository) GetAnalysisByRecordingID(ctx context.Context, recordingID uuid.UUID) (*models.Analysis, error) {
	analysis := &models.Analysis{}
	query := `
		SELECT id, recording_id, transcription_id, time_on_learning, science_of_learning,
		       supportive_environment_score, supportive_environment_behaviors,
		       positive_expectations_score, positive_expectations_behaviors,
		       lesson_facilitation_score, lesson_facilitation_behaviors,
		       checks_understanding_score, checks_understanding_behaviors,
		       feedback_score, feedback_behaviors,
		       critical_thinking_score, critical_thinking_behaviors,
		       autonomy_score, autonomy_behaviors,
		       perseverance_score, perseverance_behaviors,
		       social_collaborative_score, social_collaborative_behaviors,
		       overall_score, summary, strengths, areas_for_improvement, recommendations,
		       ai_model_used, confidence_score, processing_time_ms, created_at
		FROM analyses WHERE recording_id = $1
	`
	err := r.db.QueryRowContext(ctx, query, recordingID).Scan(
		&analysis.ID, &analysis.RecordingID, &analysis.TranscriptionID, &analysis.TimeOnLearning, &analysis.ScienceOfLearning,
		&analysis.SupportiveEnvironmentScore, &analysis.SupportiveEnvironmentBehaviors,
		&analysis.PositiveExpectationsScore, &analysis.PositiveExpectationsBehaviors,
		&analysis.LessonFacilitationScore, &analysis.LessonFacilitationBehaviors,
		&analysis.ChecksUnderstandingScore, &analysis.ChecksUnderstandingBehaviors,
		&analysis.FeedbackScore, &analysis.FeedbackBehaviors,
		&analysis.CriticalThinkingScore, &analysis.CriticalThinkingBehaviors,
		&analysis.AutonomyScore, &analysis.AutonomyBehaviors,
		&analysis.PerseveranceScore, &analysis.PerseveranceBehaviors,
		&analysis.SocialCollaborativeScore, &analysis.SocialCollaborativeBehaviors,
		&analysis.OverallScore, &analysis.Summary, &analysis.Strengths,
		&analysis.AreasForImprovement, &analysis.Recommendations,
		&analysis.AIModelUsed, &analysis.ConfidenceScore, &analysis.ProcessingTimeMs,
		&analysis.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return analysis, err
}

func (r *Repository) GetAnalysesByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Analysis, error) {
	query := `
		SELECT a.id, a.recording_id, a.transcription_id, a.time_on_learning, a.science_of_learning,
		       a.supportive_environment_score, a.supportive_environment_behaviors,
		       a.positive_expectations_score, a.positive_expectations_behaviors,
		       a.lesson_facilitation_score, a.lesson_facilitation_behaviors,
		       a.checks_understanding_score, a.checks_understanding_behaviors,
		       a.feedback_score, a.feedback_behaviors,
		       a.critical_thinking_score, a.critical_thinking_behaviors,
		       a.autonomy_score, a.autonomy_behaviors,
		       a.perseverance_score, a.perseverance_behaviors,
		       a.social_collaborative_score, a.social_collaborative_behaviors,
		       a.overall_score, a.summary, a.strengths, a.areas_for_improvement, a.recommendations,
		       a.ai_model_used, a.confidence_score, a.processing_time_ms, a.created_at
		FROM analyses a
		JOIN recordings r ON a.recording_id = r.id
		WHERE r.user_id = $1
		ORDER BY a.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analyses []*models.Analysis
	for rows.Next() {
		analysis := &models.Analysis{}
		err := rows.Scan(
			&analysis.ID, &analysis.RecordingID, &analysis.TranscriptionID, &analysis.TimeOnLearning, &analysis.ScienceOfLearning,
			&analysis.SupportiveEnvironmentScore, &analysis.SupportiveEnvironmentBehaviors,
			&analysis.PositiveExpectationsScore, &analysis.PositiveExpectationsBehaviors,
			&analysis.LessonFacilitationScore, &analysis.LessonFacilitationBehaviors,
			&analysis.ChecksUnderstandingScore, &analysis.ChecksUnderstandingBehaviors,
			&analysis.FeedbackScore, &analysis.FeedbackBehaviors,
			&analysis.CriticalThinkingScore, &analysis.CriticalThinkingBehaviors,
			&analysis.AutonomyScore, &analysis.AutonomyBehaviors,
			&analysis.PerseveranceScore, &analysis.PerseveranceBehaviors,
			&analysis.SocialCollaborativeScore, &analysis.SocialCollaborativeBehaviors,
			&analysis.OverallScore, &analysis.Summary, &analysis.Strengths,
			&analysis.AreasForImprovement, &analysis.Recommendations,
			&analysis.AIModelUsed, &analysis.ConfidenceScore, &analysis.ProcessingTimeMs,
			&analysis.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		analyses = append(analyses, analysis)
	}
	return analyses, rows.Err()
}

// Chat operations

func (r *Repository) CreateChatSession(ctx context.Context, session *models.ChatSession) error {
	query := `
		INSERT INTO chat_sessions (user_id, analysis_id, updated_at)
		VALUES ($1, $2, CURRENT_TIMESTAMP)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRowContext(ctx, query, session.UserID, session.AnalysisID).Scan(&session.ID, &session.CreatedAt, &session.UpdatedAt)
}

func (r *Repository) GetChatSessionByID(ctx context.Context, id uuid.UUID) (*models.ChatSession, error) {
	session := &models.ChatSession{}
	query := `SELECT id, user_id, analysis_id, created_at FROM chat_sessions WHERE id = $1`
	err := r.db.QueryRowContext(ctx, query, id).Scan(&session.ID, &session.UserID, &session.AnalysisID, &session.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return session, err
}

func (r *Repository) GetChatSessionsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.ChatSessionSummary, error) {
	query := `
		SELECT c.id, c.user_id, c.analysis_id, c.created_at, c.updated_at,
		       r.title as lesson_title, r.subject, r.grade_level
		FROM chat_sessions c
		LEFT JOIN analyses a ON c.analysis_id = a.id
		LEFT JOIN recordings r ON a.recording_id = r.id
		WHERE c.user_id = $1
		ORDER BY c.updated_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*models.ChatSessionSummary
	for rows.Next() {
		s := &models.ChatSessionSummary{}
		err := rows.Scan(
			&s.ID, &s.UserID, &s.AnalysisID, &s.CreatedAt, &s.UpdatedAt,
			&s.LessonTitle, &s.Subject, &s.GradeLevel,
		)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func (r *Repository) CreateChatMessage(ctx context.Context, message *models.ChatMessage) error {
	// First insert the message
	query := `
		INSERT INTO chat_messages (session_id, role, content)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	err := r.db.QueryRowContext(ctx, query, message.SessionID, message.Role, message.Content).Scan(&message.ID, &message.CreatedAt)
	if err != nil {
		return err
	}

	// Then update the session's updated_at timestamp
	updateQuery := `UPDATE chat_sessions SET updated_at = $1 WHERE id = $2`
	_, err = r.db.ExecContext(ctx, updateQuery, message.CreatedAt, message.SessionID)
	return err
}

func (r *Repository) GetChatMessagesBySessionID(ctx context.Context, sessionID uuid.UUID) ([]*models.ChatMessage, error) {
	query := `
		SELECT id, session_id, role, content, created_at
		FROM chat_messages
		WHERE session_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*models.ChatMessage
	for rows.Next() {
		message := &models.ChatMessage{}
		err := rows.Scan(&message.ID, &message.SessionID, &message.Role, &message.Content, &message.CreatedAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, nil
}

func (r *Repository) DeleteChatSession(ctx context.Context, sessionID uuid.UUID) error {
	// Delete messages first (foreign key constraint)
	if _, err := r.db.ExecContext(ctx, `DELETE FROM chat_messages WHERE session_id = $1`, sessionID); err != nil {
		return err
	}

	// Delete session
	result, err := r.db.ExecContext(ctx, `DELETE FROM chat_sessions WHERE id = $1`, sessionID)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return nil // Already deleted or didn't exist, treat as success
	}

	return nil
}

// Progress operations

func (r *Repository) GetProgressByUserID(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) (*models.ProgressSnapshot, error) {
	// Calculate progress metrics
	query := `
		SELECT 
			COUNT(DISTINCT r.id) as total_recordings,
			AVG(a.overall_score) as average_overall_score
		FROM recordings r
		LEFT JOIN analyses a ON r.id = a.recording_id
		WHERE r.user_id = $1 
		  AND r.created_at >= $2 
		  AND r.created_at <= $3
	`

	var totalRecordings int
	var avgScore sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, userID, startDate, endDate).Scan(&totalRecordings, &avgScore)
	if err != nil {
		return nil, err
	}

	progress := &models.ProgressSnapshot{
		ID:              uuid.New(),
		UserID:          userID,
		PeriodStart:     startDate,
		PeriodEnd:       endDate,
		TotalRecordings: totalRecordings,
		CreatedAt:       time.Now(),
	}

	if avgScore.Valid {
		progress.AverageOverallScore = &avgScore.Float64
	}

	return progress, nil
}

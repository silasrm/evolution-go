package message_handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/evolution-foundation/evolution-go/pkg/config"
	instance_model "github.com/evolution-foundation/evolution-go/pkg/instance/model"
	message_repository "github.com/evolution-foundation/evolution-go/pkg/message/repository"
	"github.com/gin-gonic/gin"
)

const disabledMessage = "A telemetria de mensagens está desativada. Ative DATABASE_SAVE_MESSAGES=true no .env e reinicie a aplicação para registrar novas mensagens."

type TelemetryHandler interface {
	Status(ctx *gin.Context)
	List(ctx *gin.Context)
	Summary(ctx *gin.Context)
}

type telemetryHandler struct {
	repository message_repository.MessageRepository
	config     *config.Config
}

func NewTelemetryHandler(repository message_repository.MessageRepository, cfg *config.Config) TelemetryHandler {
	return &telemetryHandler{repository: repository, config: cfg}
}

func currentInstance(ctx *gin.Context) *instance_model.Instance {
	getInstance := ctx.MustGet("instance")
	instance, ok := getInstance.(*instance_model.Instance)
	if !ok {
		return nil
	}
	return instance
}

func parseFilters(ctx *gin.Context, instanceId string) message_repository.MessageFilter {
	filter := message_repository.MessageFilter{
		InstanceId:    instanceId,
		Direction:     ctx.Query("direction"),
		Status:        ctx.Query("status"),
		WebhookStatus: ctx.Query("webhook_status"),
	}

	if from := ctx.Query("from"); from != "" {
		if t, err := time.Parse(time.RFC3339, from); err == nil {
			filter.From = &t
		} else if t, err := time.Parse("2006-01-02", from); err == nil {
			filter.From = &t
		}
	}
	if to := ctx.Query("to"); to != "" {
		if t, err := time.Parse(time.RFC3339, to); err == nil {
			filter.To = &t
		} else if t, err := time.Parse("2006-01-02", to); err == nil {
			end := t.Add(24 * time.Hour)
			filter.To = &end
		}
	}
	if limit, err := strconv.Atoi(ctx.Query("limit")); err == nil {
		filter.Limit = limit
	}
	if offset, err := strconv.Atoi(ctx.Query("offset")); err == nil {
		filter.Offset = offset
	}

	return filter
}

// Status retorna se a telemetria (DATABASE_SAVE_MESSAGES) está ativa.
// @Summary Telemetry status
// @Tags Telemetry
// @Success 200 {object} gin.H
// @Router /telemetry/status [get]
func (t *telemetryHandler) Status(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"enabled": t.config.DatabaseSaveMessages,
		"message": disabledMessage,
	})
}

// List lista as mensagens registradas da instância autenticada.
// @Summary List message telemetry
// @Tags Telemetry
// @Success 200 {object} gin.H
// @Router /telemetry/messages [get]
func (t *telemetryHandler) List(ctx *gin.Context) {
	if !t.config.DatabaseSaveMessages {
		ctx.JSON(http.StatusForbidden, gin.H{"enabled": false, "error": disabledMessage})
		return
	}

	instance := currentInstance(ctx)
	if instance == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "instance not found"})
		return
	}

	filter := parseFilters(ctx, instance.Id)
	if filter.Limit <= 0 || filter.Limit > 500 {
		filter.Limit = 50
	}

	messages, total, err := t.repository.ListMessages(filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"enabled": true,
		"total":   total,
		"limit":   filter.Limit,
		"offset":  filter.Offset,
		"data":    messages,
	})
}

// Summary retorna os contadores agregados da instância autenticada.
// @Summary Message telemetry summary
// @Tags Telemetry
// @Success 200 {object} gin.H
// @Router /telemetry/summary [get]
func (t *telemetryHandler) Summary(ctx *gin.Context) {
	if !t.config.DatabaseSaveMessages {
		ctx.JSON(http.StatusForbidden, gin.H{"enabled": false, "error": disabledMessage})
		return
	}

	instance := currentInstance(ctx)
	if instance == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "instance not found"})
		return
	}

	summary, err := t.repository.MessageSummary(parseFilters(ctx, instance.Id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"enabled": true,
		"summary": summary,
	})
}

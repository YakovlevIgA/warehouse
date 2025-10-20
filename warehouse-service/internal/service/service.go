package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"seventhOne/internal/dto"
	"seventhOne/internal/models"
	"seventhOne/internal/repo"
	"seventhOne/pkg/validator"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/ginext"
)

type Service interface {
	CreateItem(ctx *ginext.Context)
	GetItems(ctx *ginext.Context)
	UpdateItem(ctx *ginext.Context)
	DeleteItem(ctx *ginext.Context)
	GetItemHistory(ctx *ginext.Context)
}

type service struct {
	repo repo.Repository
	log  *zerolog.Logger
}

func NewService(repo repo.Repository, logger *zerolog.Logger) Service {
	return &service{
		repo: repo,
		log:  logger,
	}
}

func (s *service) CreateItem(ctx *ginext.Context) {
	var req dto.CreateItemRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		s.log.Error().Err(err).Msg("failed to parse create item request")
		dto.BadResponseError(ctx, dto.FieldIncorrect, "Invalid JSON format")
		return
	}

	if verr := validator.Validate(ctx, req); verr != nil {
		s.log.Warn().Msgf("validation failed: %v", verr)
		dto.BadResponseError(ctx, dto.FieldIncorrect, fmt.Sprintf("%v", verr))
		return
	}

	userIDVal, exists := ctx.Get("userID")
	if !exists {
		dto.InternalServerError(ctx)
		return
	}
	userID, ok := userIDVal.(int64)
	if !ok {
		dto.InternalServerError(ctx)
		return
	}

	item := &models.Item{
		Name:        req.Name,
		Description: req.Description,
		Quantity:    req.Quantity,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		CreatedBy:   int(userID),
	}

	if err := s.repo.SetCurrentUser(ctx, int(userID)); err != nil {
		s.log.Error().Err(err).Msg("failed to set user_id in session")
		dto.InternalServerError(ctx)
		return
	}

	id, err := s.repo.CreateItem(ctx, item)
	if err != nil {
		s.log.Error().Err(err).Msg("failed to create item in DB")
		dto.InternalServerError(ctx)
		return
	}

	item.ID = id
	dto.SuccessCreatedResponse(ctx, dto.ItemResponse{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Quantity:    item.Quantity,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
		CreatedBy:   item.CreatedBy,
	})
}

func (s *service) GetItems(ctx *ginext.Context) {
	items, err := s.repo.GetItems(ctx)
	if err != nil {
		s.log.Error().Err(err).Msg("failed to get items")
		dto.InternalServerError(ctx)
		return
	}

	resp := make([]dto.ItemResponse, 0, len(items))
	for _, i := range items {
		resp = append(resp, dto.ItemResponse{
			ID:          i.ID,
			Name:        i.Name,
			Description: i.Description,
			Quantity:    i.Quantity,
			CreatedAt:   i.CreatedAt,
			UpdatedAt:   i.UpdatedAt,
			CreatedBy:   i.CreatedBy,
		})
	}

	dto.SuccessResponse(ctx, resp)
}

func (s *service) UpdateItem(ctx *ginext.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		dto.FieldBadFormatError(ctx, "id")
		return
	}

	var req dto.UpdateItemRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		dto.FieldBadFormatError(ctx, "body")
		return
	}

	if verr := validator.Validate(ctx, req); verr != nil {
		dto.BadResponseError(ctx, dto.FieldIncorrect, fmt.Sprintf("%v", verr))
		return
	}

	oldItem, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			dto.BadResponseError(ctx, "NOT_FOUND", fmt.Sprintf("Item with id %d not found", id))
			return
		}
		s.log.Error().Err(err).Msg("failed to get item before update")
		dto.InternalServerError(ctx)
		return
	}

	userIDVal, exists := ctx.Get("userID")
	if !exists {
		dto.InternalServerError(ctx)
		return
	}
	userID, ok := userIDVal.(int64)
	if !ok {
		dto.InternalServerError(ctx)
		return
	}

	if err := s.repo.SetCurrentUser(ctx, int(userID)); err != nil {
		s.log.Error().Err(err).Msg("failed to set user_id in session")
		dto.InternalServerError(ctx)
		return
	}

	newItem := models.Item{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Quantity:    req.Quantity,
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.UpdateItem(ctx, &newItem); err != nil {
		s.log.Error().Err(err).Msg("failed to update item")
		dto.InternalServerError(ctx)
		return
	}

	dto.SuccessResponse(ctx, dto.ItemResponse{
		ID:          newItem.ID,
		Name:        newItem.Name,
		Description: newItem.Description,
		Quantity:    newItem.Quantity,
		CreatedAt:   oldItem.CreatedAt,
		UpdatedAt:   newItem.UpdatedAt,
		CreatedBy:   oldItem.CreatedBy,
	})
}

func (s *service) DeleteItem(ctx *ginext.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		dto.FieldBadFormatError(ctx, "id")
		return
	}

	_, err = s.repo.GetItemByID(ctx, id)
	if err != nil {
		dto.BadResponseError(ctx, "NOT_FOUND", fmt.Sprintf("Item with id %d not found", id))
		return
	}

	userIDVal, exists := ctx.Get("userID")
	if !exists {
		dto.InternalServerError(ctx)
		return
	}
	userID, ok := userIDVal.(int64)
	if !ok {
		dto.InternalServerError(ctx)
		return
	}

	if err := s.repo.SetCurrentUser(ctx, int(userID)); err != nil {
		s.log.Error().Err(err).Msg("failed to set user_id in session")
		dto.InternalServerError(ctx)
		return
	}

	if err := s.repo.DeleteItem(ctx, id); err != nil {
		s.log.Error().Err(err).Msg("failed to delete item")
		dto.InternalServerError(ctx)
		return
	}

	dto.SuccessResponse(ctx, map[string]string{"status": "deleted"})
}

func (s *service) GetItemHistory(ctx *ginext.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		dto.FieldBadFormatError(ctx, "id")
		return
	}

	history, err := s.repo.GetItemHistory(ctx, id)
	if err != nil {
		s.log.Error().Err(err).Msg("failed to get item history")
		dto.InternalServerError(ctx)
		return
	}

	resp := make([]dto.ItemHistoryResponse, 0, len(history))
	for _, h := range history {
		resp = append(resp, dto.ItemHistoryResponse{
			ID:             h.ID,
			ItemID:         h.ItemID,
			Action:         h.Action,
			OldName:        h.OldName,
			OldDescription: h.OldDescription,
			OldQuantity:    h.OldQuantity,
			NewName:        h.NewName,
			NewDescription: h.NewDescription,
			NewQuantity:    h.NewQuantity,
			ChangedAt:      h.ChangedAt,
			ChangedBy:      h.ChangedBy,
			CreatedBy:      h.CreatedBy,
		})
	}

	dto.SuccessResponse(ctx, resp)
}

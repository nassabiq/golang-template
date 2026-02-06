package handler

import (
	"context"
	"log/slog"

	"github.com/nassabiq/golang-template/internal/modules/{{MODULE|lower}}/domain"
	"github.com/nassabiq/golang-template/internal/modules/{{MODULE|lower}}/dto"
	"github.com/nassabiq/golang-template/internal/modules/{{MODULE|lower}}/usecase"
	"github.com/nassabiq/golang-template/internal/shared/response"
	proto "github.com/nassabiq/golang-template/proto/{{MODULE|lower}}"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type {{MODULE}}Handler struct {
	proto.Unimplemented{{MODULE}}ServiceServer
	usecase usecase.{{MODULE}}UsecaseInterface
}

func New{{MODULE}}Handler(usecase *usecase.{{MODULE}}Usecase) *{{MODULE}}Handler {
	return &{{MODULE}}Handler{
		usecase: usecase,
	}
}

func (h *{{MODULE}}Handler) FindAll(ctx context.Context, req *proto.FindAllRequest) (*proto.{{MODULE}}ListResponse, error) {
	// Example mapping
	request := &dto.FindAllRequest{
		Page:  int(req.GetPage()),
		Limit: int(req.GetLimit()),
	}

	res, err := h.usecase.FindAll(ctx, request)
	if err != nil {
		slog.ErrorContext(ctx, "[{{MODULE}}Handler.FindAll] Error", "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &proto.{{MODULE}}ListResponse{
		// Data: res.Data,
		Metadata: response.Ok(),
	}, nil
}

func (h *{{MODULE}}Handler) FindById(ctx context.Context, req *proto.FindByIdRequest) (*proto.{{MODULE}}Response, error) {
	res, err := h.usecase.FindById(ctx, req.GetId())
	if err != nil {
		if err == domain.Err{{MODULE}}NotFound {
			return nil, status.Error(codes.NotFound, "not found")
		}
		slog.ErrorContext(ctx, "[{{MODULE}}Handler.FindById] Error", "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}
    
    // Placeholder response
	return &proto.{{MODULE}}Response{
        Id: res.ID,
		Metadata: response.Ok(),
	}, nil
}

func (h *{{MODULE}}Handler) Create(ctx context.Context, req *proto.CreateRequest) (*proto.{{MODULE}}Response, error) {
	request := &dto.CreateRequest{
		// Map fields
	}

	res, err := h.usecase.Create(ctx, request)
	if err != nil {
		slog.ErrorContext(ctx, "[{{MODULE}}Handler.Create] Error", "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &proto.{{MODULE}}Response{
        Id: res.ID,
		Metadata: response.Created(),
	}, nil
}

func (h *{{MODULE}}Handler) Update(ctx context.Context, req *proto.UpdateRequest) (*proto.{{MODULE}}Response, error) {
	request := &dto.UpdateRequest{
		ID: req.GetId(),
		// Map other fields
	}

	res, err := h.usecase.Update(ctx, request)
	if err != nil {
		if err == domain.Err{{MODULE}}NotFound {
			return nil, status.Error(codes.NotFound, "not found")
		}
		slog.ErrorContext(ctx, "[{{MODULE}}Handler.Update] Error", "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &proto.{{MODULE}}Response{
        Id: res.ID,
		Metadata: response.Ok(),
	}, nil
}

func (h *{{MODULE}}Handler) Delete(ctx context.Context, req *proto.DeleteRequest) (*proto.Empty, error) {
	err := h.usecase.Delete(ctx, req.GetId())
	if err != nil {
		if err == domain.Err{{MODULE}}NotFound {
			return nil, status.Error(codes.NotFound, "not found")
		}
		slog.ErrorContext(ctx, "[{{MODULE}}Handler.Delete] Error", "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &proto.Empty{}, nil
}
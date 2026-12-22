package grpc

import (
	"context"
	"time"

	"google.golang.org/grpc"

	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	workerpb "github.com/RinatGazizullin/searchive/gen/go/worker/v1"
)

type WorkerService interface {
	FetchNextJob(ctx context.Context, input appindexing.FetchJobInput) (appindexing.FetchJobResult, error)
	PublishResult(ctx context.Context, input appindexing.PublishResultInput) (appindexing.PublishResultOutput, error)
}

type ContentWorkerServer struct {
	workerpb.UnimplementedContentWorkerServiceServer
	service WorkerService
}

func NewContentWorkerServer(service WorkerService) *ContentWorkerServer {
	return &ContentWorkerServer{service: service}
}

func NewGRPCServer(service WorkerService, workerToken string, opts ...grpc.ServerOption) *grpc.Server {
	serverOpts := make([]grpc.ServerOption, 0, len(opts)+1)
	serverOpts = append(serverOpts, grpc.ChainUnaryInterceptor(NewWorkerAuthInterceptor(workerToken)))
	serverOpts = append(serverOpts, opts...)
	srv := grpc.NewServer(serverOpts...)
	workerpb.RegisterContentWorkerServiceServer(srv, NewContentWorkerServer(service))
	return srv
}

func (s *ContentWorkerServer) FetchJob(ctx context.Context, req *workerpb.FetchJobRequest) (*workerpb.FetchJobResponse, error) {
	res, err := s.service.FetchNextJob(ctx, appindexing.FetchJobInput{
		WorkerID:    req.GetWorkerId(),
		WaitSeconds: req.GetWaitSeconds(),
	})
	if err != nil {
		return nil, MapDomainError(err)
	}
	if !res.HasJob {
		return &workerpb.FetchJobResponse{HasJob: false}, nil
	}
	return &workerpb.FetchJobResponse{
		HasJob:            true,
		JobId:             res.JobID,
		JobType:           toProtoJobType(res.JobType),
		SnapshotId:        res.SnapshotID,
		FileKind:          toProtoFileKind(res.FileKind),
		MimeType:          res.MimeType,
		SourceDownloadUrl: res.SourceDownloadURL,
		PreviewUploadUrl:  res.PreviewUploadURL,
		FullTextUploadUrl: res.FullTextUploadURL,
		DeleteUrl:         res.DeleteURL,
		LeaseSeconds:      res.LeaseSeconds,
		ExpectedSize:      res.ExpectedSize,
		FileName:          res.FileName,
	}, nil
}

func (s *ContentWorkerServer) PublishResult(ctx context.Context, req *workerpb.PublishResultRequest) (*workerpb.PublishResultResponse, error) {
	var takenAt *time.Time
	if req.GetTakenAt() != nil {
		t := req.GetTakenAt().AsTime()
		takenAt = &t
	}

	out, err := s.service.PublishResult(ctx, appindexing.PublishResultInput{
		JobID:            req.GetJobId(),
		Success:          req.GetSuccess(),
		ErrorMessage:     req.GetErrorMessage(),
		SHA256:           req.GetSha256(),
		ActualSize:       req.GetActualSize(),
		PreviewUploaded:  req.GetPreviewUploaded(),
		FullTextUploaded: req.GetFullTextUploaded(),
		SnippetText:      req.GetSnippetText(),
		FullText:         req.GetFullText(),
		AutoTags:         req.GetAutoTags(),
		TakenAt:          takenAt,
		CameraModel:      req.CameraModel,
		Latitude:         req.Latitude,
		Longitude:        req.Longitude,
		Warnings:         req.GetWarnings(),
	})
	if err != nil {
		return nil, MapDomainError(err)
	}
	return &workerpb.PublishResultResponse{
		Accepted:     out.Accepted,
		Deduplicated: out.Deduplicated,
	}, nil
}

func toProtoJobType(t domainindexing.JobType) workerpb.JobType {
	switch t {
	case domainindexing.JobTypeProcessSnapshot:
		return workerpb.JobType_JOB_TYPE_PROCESS_SNAPSHOT
	case domainindexing.JobTypeDeleteBlob:
		return workerpb.JobType_JOB_TYPE_DELETE_BLOB
	default:
		return workerpb.JobType_JOB_TYPE_UNSPECIFIED
	}
}

func toProtoFileKind(k domainindexing.FileKind) workerpb.FileKind {
	switch k {
	case domainindexing.FileKindDocument:
		return workerpb.FileKind_FILE_KIND_DOCUMENT
	case domainindexing.FileKindImage:
		return workerpb.FileKind_FILE_KIND_IMAGE
	case domainindexing.FileKindOther:
		return workerpb.FileKind_FILE_KIND_OTHER
	default:
		return workerpb.FileKind_FILE_KIND_UNSPECIFIED
	}
}

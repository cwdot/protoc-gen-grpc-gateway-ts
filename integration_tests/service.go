package main

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type RealCounterService struct {
	UnimplementedCounterServiceServer
}

func (r *RealCounterService) ExternalMessage(ctx context.Context, request *ExternalRequest) (*ExternalResponse, error) {
	return &ExternalResponse{
		Result: request.GetContent() + "!!",
	}, nil
}

func (r *RealCounterService) Increment(c context.Context, req *UnaryRequest) (*UnaryResponse, error) {
	return &UnaryResponse{
		Result: req.GetCounter() + 1,
	}, nil
}

func (r *RealCounterService) FailingIncrement(c context.Context, req *UnaryRequest) (*UnaryResponse, error) {
	return nil, status.Errorf(codes.Unavailable, "this increment does not work")
}

func (r *RealCounterService) EchoBinary(c context.Context, req *BinaryRequest) (*BinaryResponse, error) {
	return &BinaryResponse{
		Data: req.GetData(),
	}, nil
}

func (r *RealCounterService) StreamingIncrements(req *StreamingRequest, service CounterService_StreamingIncrementsServer) error {
	times := 5
	counter := req.GetCounter()

	for range times {
		counter++
		err := service.Send(&StreamingResponse{
			Result: counter,
		})
		if err != nil {
			return err
		}

		time.Sleep(200 * time.Millisecond)
	}

	return nil
}

func (r *RealCounterService) HTTPGet(ctx context.Context, req *HttpGetRequest) (*HttpGetResponse, error) {
	return &HttpGetResponse{
		Result: req.GetNumToIncrease() + 1,
	}, nil
}

func (r *RealCounterService) HTTPPostWithNestedBodyPath(ctx context.Context, in *HttpPostRequest) (*HttpPostResponse, error) {
	return &HttpPostResponse{
		PostResult: in.GetA() + in.GetReq().GetB(),
	}, nil
}

func (r *RealCounterService) HTTPPostWithSnakeCaseBodyPath(ctx context.Context, in *HttpPostSnakeCaseBodyRequest) (*HttpPostResponse, error) {
	return &HttpPostResponse{
		PostResult: in.GetA() + in.GetPostBody().GetB(),
	}, nil
}

func (r *RealCounterService) HTTPPostWithStarBodyPath(ctx context.Context, in *HttpPostRequest) (*HttpPostResponse, error) {
	return &HttpPostResponse{
		PostResult: in.GetA() + in.GetReq().GetB() + in.GetC(),
	}, nil
}

func (r *RealCounterService) HTTPPatch(ctx context.Context, in *HttpPatchRequest) (*HttpPatchResponse, error) {
	return &HttpPatchResponse{
		PatchResult: in.GetA() + in.GetC(),
	}, nil
}

func (r *RealCounterService) HTTPDelete(ctx context.Context, req *HttpDeleteRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (r *RealCounterService) HTTPGetWithURLSearchParams(ctx context.Context, in *HTTPGetWithURLSearchParamsRequest) (*HTTPGetWithURLSearchParamsResponse, error) {
	totalC := 0
	for _, c := range in.GetC() {
		totalC += int(c)
	}
	return &HTTPGetWithURLSearchParamsResponse{
		UrlSearchParamsResult: in.GetA() + in.GetPostReq().GetB() + in.GetExtMsg().GetD() + int32(totalC),
	}, nil
}

func (r *RealCounterService) HTTPGetWithZeroValueURLSearchParams(ctx context.Context, in *HTTPGetWithZeroValueURLSearchParamsRequest) (*HTTPGetWithZeroValueURLSearchParamsResponse, error) {
	var incrementedD []int32
	for _, d := range in.GetZeroValueMsg().GetD() {
		incrementedD = append(incrementedD, d+1)
	}
	return &HTTPGetWithZeroValueURLSearchParamsResponse{
		A: in.GetA(),
		B: in.GetB() + "hello",
		ZeroValueMsg: &ZeroValueMsg{
			C: in.GetZeroValueMsg().GetC() + 1,
			D: incrementedD,
			E: !in.GetZeroValueMsg().GetE(),
		},
	}, nil
}

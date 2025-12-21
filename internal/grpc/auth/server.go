package authgrpc

import (
	"context"
	"fmt"

	ssov1 "github.com/AyBalatsan/protoc/gen/go/sso"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Auth interface {
	Login(
		ctx context.Context,
		email string,
		password string,
		appID int,
	) (token string, err error)
	RegisterNewUser(
		ctx context.Context,
		email string,
		password string,
	) (UserId int64, err error)
	IsAdmin(
		ctx context.Context,
		UserId int64,
	) (bool, error)
	// Logout(
	// 	ctx context.Context,
	// 	UserId int64,
	// ) (bool, error)
}

const (
	emptyValue = 0
)

// var _ ssov1.OauthServer = &serverAPI{}

type serverAPI struct {
	// это заготовка/скелет для реальной продакшн-реализации. Он содержит все необходимые методы, но они возвращают ошибку "не реализовано". Ваша задача — написать под них свою бизнес-логику.
	ssov1.UnimplementedOauthServer
	// это тестовый/заглушечный сервер для локальной разработки. Он пропускает все проверки (токенов, прав) и всегда возвращает "успех".
	// ssov1.UnsafeOauthServer
	auth Auth
}

func Register(gRPCServer *grpc.Server, auth Auth) {
	ssov1.RegisterOauthServer(gRPCServer, &serverAPI{auth: auth})
}

func (s *serverAPI) Login(ctx context.Context, req *ssov1.LoginRequest) (*ssov1.LoginResponse, error) {
	if err := checkReqLogin(req); err != nil {
		return nil, err
	}
	// TODO: сервисный слой
	token, err := s.auth.Login(ctx, req.GetEmail(), req.GetPassword(), int(req.GetAppId()))
	if err != nil {
		// TODO добавить обработку ошибок
		return nil, status.Error(codes.Internal, "internal err")
	}
	return &ssov1.LoginResponse{
		Token: token,
	}, nil
}

func (s *serverAPI) Register(ctx context.Context, req *ssov1.RegisterRequest) (*ssov1.RegisterResponse, error) {
	if err := checkReqRegister(req); err != nil {
		return nil, err
	}
	user, err := s.auth.RegisterNewUser(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		// TODO добавить обработку ошибок
		return nil, status.Error(codes.Internal, "internal err")
	}
	return &ssov1.RegisterResponse{
		UserId: user,
	}, nil
}
func (s *serverAPI) IsAdmin(ctx context.Context, req *ssov1.IsAdminRequest) (*ssov1.IsAdminResponse, error) {
	if req.GetUserId() == emptyValue {
		return nil, status.Error(codes.InvalidArgument, "email or password")
	}
	IsAdmin, err := s.auth.IsAdmin(ctx, req.GetUserId())
	if err != nil {
		// TODO добавить обработку ошибок
		return nil, status.Error(codes.Internal, "internal err")
	}
	return &ssov1.IsAdminResponse{
		IsAdmin: IsAdmin,
	}, nil

}
func (s *serverAPI) Logout(ctx context.Context, req *ssov1.LogoutRequest) (*ssov1.LogoutResponse, error) {
	fmt.Println("aaaaaaaaaaaaaaaaaaaaaaa Logout")

	panic("implement me")
}

// func checkReqLogin(req *ssov1.LoginRequest) error {
// 	if req.GetEmail() == "" {
// 		return status.Error(codes.InvalidArgument, "email or password")
// 	}

// 	if req.GetPassword() == "" {
// 		return status.Error(codes.InvalidArgument, "password is required")
// 	}
// 	if req.GetAppId() == emptyValue {
// 		return status.Error(codes.InvalidArgument, "app_id is required")
// 	}
// 	return nil
// }

//

func CheckRequired(getters ...func() bool) error {
	for _, getter := range getters {
		if !getter() {
			return status.Error(codes.InvalidArgument, "required field is missing")
		}
	}
	return nil
}

func checkReqLogin(req *ssov1.LoginRequest) error {
	return CheckRequired(
		func() bool { return req.GetEmail() != "" },
		func() bool { return req.GetPassword() != "" },
		func() bool { return req.GetAppId() != 0 }, // или req.GetAppId() != emptyValue
	)
}
func checkReqRegister(req *ssov1.RegisterRequest) error {
	return CheckRequired(
		func() bool { return req.GetEmail() != "" },
		func() bool { return req.GetPassword() != "" },
	)
}

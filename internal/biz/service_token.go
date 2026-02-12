package biz

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hscope"
	"gitlab.com/wenill/go-helper/htoken"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"golang.org/x/crypto/bcrypt"
)

type ServiceTokenUsecase struct {
	repo             IAccountRepo
	refreshTokenRepo IRefreshTokenRepo
	log              *log.Helper
	cf               *conf.Config
}

func NewServiceTokenUsecase(
	repo IAccountRepo,
	refreshTokenRepo IRefreshTokenRepo,
	logger log.Logger,
	cf *conf.Config,
) *ServiceTokenUsecase {
	return &ServiceTokenUsecase{
		repo:             repo,
		refreshTokenRepo: refreshTokenRepo,
		log:              log.NewHelper(log.With(logger, "biz", "service_token")),
		cf:               cf,
	}
}

func (uc *ServiceTokenUsecase) GetAccessToken(ctx context.Context, req *pb.GetAccessTokenRequest) (*pb.GetAccessTokenReply, error) {
	acc, err := uc.Login(ctx, &model.Account{
		Username: req.GetClientId(),
		Password: req.GetClientSecret(),
		Kind:     1, // Default kind for service, though Login mainly checks creds
	})
	if err != nil {
		return nil, err
	}

	accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey(), nil)
	if err != nil {
		return nil, err
	}

	refreshToken, err := uc.GenerateRefreshToken(acc, uc.cf.GetAuth().GetPrivateKey(), nil)
	if err != nil {
		return nil, err
	}

	return &pb.GetAccessTokenReply{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    exp,
		RefreshToken: refreshToken,
		Scope:        "",
	}, nil
}

func (uc *ServiceTokenUsecase) GenerateAccessToken(account *model.Account, privateKey string, data map[string]interface{}) (string, int32, error) {
	expire := time.Hour

	scopesHash, err := hscope.EncodeScopes(account.Scopes)
	if err != nil {
		return "", 0, err
	}

	claims := htoken.AccessTokenClaims{
		UserID:     account.ID,
		Name:       account.Name,
		Username:   account.Username,
		Kind:       account.Kind,
		ScopesHash: scopesHash,
		Version:    uc.cf.GetAuth().GetVersion(),
		TokenType:  htoken.AccessTokenType,
		Data:       data,
		BaseToken: htoken.BaseToken{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	privateKeyBytes, _ := base64.StdEncoding.DecodeString(privateKey)

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, &claims)
	ss, err := token.SignedString(ed25519.PrivateKey(privateKeyBytes))
	if err != nil {
		return "", 0, err
	}

	return ss, int32(expire.Seconds()), nil
}

func (uc *ServiceTokenUsecase) GenerateRefreshToken(account *model.Account, privateKey string, data map[string]interface{}) (string, error) {
	expire := time.Now().Add(time.Hour * 24 * 30)
	uuidV7, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	tokenID := uuidV7.String()

	scopesHash, err := hscope.EncodeScopes(account.Scopes)
	if err != nil {
		return "", err
	}

	claims := htoken.RefreshTokenClaims{
		UserID:     account.ID,
		Username:   account.Username,
		Name:       account.Name,
		Kind:       account.Kind,
		TokenType:  htoken.RefreshTokenType,
		Data:       data,
		ScopesHash: scopesHash,
		BaseToken: htoken.BaseToken{
			TokenID:   tokenID,
			ExpiresAt: jwt.NewNumericDate(expire),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	privateKeyBytes, _ := base64.StdEncoding.DecodeString(privateKey)

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, &claims)
	ss, err := token.SignedString(ed25519.PrivateKey(privateKeyBytes))
	if err != nil {
		return "", err
	}

	refreshToken := &model.RefreshToken{
		ID:           tokenID,
		RefreshToken: ss,
		AccountId:    account.ID,
		ExpiresIn:    uint(expire.Unix()),
		Scope:        "service",
		Data:         data,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := uc.refreshTokenRepo.Save(context.Background(), refreshToken); err != nil {
		uc.log.Warnf("failed to save refresh token to db: %v", err)
		return "", err
	}

	return ss, nil
}

func (uc *ServiceTokenUsecase) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenReply, error) {
	claims, err := uc.ValidateRefreshToken(req.GetRefreshToken(), uc.cf.GetAuth().GetPublicKey())
	if err != nil {
		return nil, err
	}

	acc, err := uc.repo.FindById(ctx, claims.GetUserID())
	if err != nil {
		return nil, err
	}

	accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey(), claims.GetData())
	if err != nil {
		return nil, err
	}

	return &pb.RefreshTokenReply{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   exp,
		Scope:       "service",
	}, nil
}

func (uc *ServiceTokenUsecase) ValidateRefreshToken(token string, publicKey string) (htoken.IRefreshTokenClaims, error) {
	publicKeyBytes, _ := base64.StdEncoding.DecodeString(publicKey)
	claims, err := htoken.ParseRefreshToken(token, publicKeyBytes)
	return claims, err
}

func (uc *ServiceTokenUsecase) GenerateNewAuthKeyPair(_ context.Context) (ed25519.PublicKey, ed25519.PrivateKey, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, nil, err
	}
	return publicKey, privateKey, nil
}

func (uc *ServiceTokenUsecase) Login(ctx context.Context, g *model.Account) (*model.Account, error) {
	account, err := uc.repo.FindByUsername(ctx, g.Username)
	if err != nil {
		return nil, apierr.NewBadRequest("account or password not match", "A1004")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(account.Password), []byte(g.Password)); err != nil {
		return nil, apierr.NewBadRequest("account or password not match", "A1004")
	}

	return account, nil
}

func (uc *ServiceTokenUsecase) SwitchContext(_ context.Context, _ *pb.SwitchContextRequest) (*pb.SwitchContextReply, error) {
	return nil, nil
}

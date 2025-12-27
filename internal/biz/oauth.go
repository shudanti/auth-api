package biz

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"regexp"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/cast"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hlog"
	"gitlab.com/wenill/go-helper/hscope"
	"gitlab.com/wenill/go-helper/htoken"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"golang.org/x/crypto/bcrypt"
)

type OAuthUsecase struct {
	repo       IAccountRepo
	log        hlog.ILogHelper
	cf         *conf.Config
	publicKey  ed25519.PublicKey
	privateKey ed25519.PrivateKey
}

func NewOauthUsecase(
	repo IAccountRepo,
	logger log.Logger,
	cf *conf.Config,
) *OAuthUsecase {
	return &OAuthUsecase{
		repo: repo,
		log:  log.NewHelper(log.With(logger, "biz", "oauth")),
		cf:   cf,
	}
}

func (uc *OAuthUsecase) GetAccessToken(ctx context.Context, req *pb.GetAccessTokenRequest) (*pb.GetAccessTokenReply, error) {
	kind := cast.ToUint8(1)

	acc, err := uc.Login(ctx, &model.Account{
		Username: req.GetClientId(),
		Password: req.GetClientSecret(),
		Kind:     int32(kind),
	})
	if err != nil {
		return nil, err
	}

	accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey())
	if err != nil {
		return nil, err
	}

	refreshToken, err := uc.GenerateRefreshToken(acc, uc.cf.GetAuth().GetPrivateKey())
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

func (uc *OAuthUsecase) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenReply, error) {
	claims, err := uc.ValidateRefreshToken(req.GetRefreshToken(), uc.cf.GetAuth().GetPublicKey())

	if err != nil {
		return nil, err
	}
	acc, err := uc.repo.FindById(ctx, claims.GetUserID())

	if err != nil {
		return nil, err
	}
	accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey())
	if err != nil {
		return nil, err
	}

	return &pb.RefreshTokenReply{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   exp,
		Scope:       "user",
	}, nil
}

func (uc *OAuthUsecase) GenerateAccessToken(account *model.Account, privateKey string) (string, int32, error) {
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

func (uc *OAuthUsecase) GenerateRefreshToken(account *model.Account, privateKey string) (string, error) {
	expire := time.Now().Add(time.Hour * 24 * 30)
	claims := htoken.RefreshTokenClaims{
		UserID:    account.ID,
		Username:  account.Username,
		TokenType: htoken.RefreshTokenType,
		BaseToken: htoken.BaseToken{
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

	return ss, nil
}

func (uc *OAuthUsecase) ValidateRefreshToken(token string, publicKey string) (htoken.IRefreshTokenClaims, error) {
	publicKeyBytes, _ := base64.StdEncoding.DecodeString(publicKey)
	claims, err := htoken.ParseRefreshToken(token, publicKeyBytes)
	return claims, err
}

func (uc *OAuthUsecase) GenerateNewAuthKeyPair(_ context.Context) (ed25519.PublicKey, ed25519.PrivateKey, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, nil, err
	}

	return publicKey, privateKey, nil
}

func (uc *OAuthUsecase) Login(ctx context.Context, g *model.Account) (*model.Account, error) {
	var account *model.Account
	var err error

	if strings.Contains(g.Username, "@") {
		account, err = uc.repo.FindByEmail(ctx, g.Username)
	} else if matched, _ := regexp.MatchString(`^\+?[0-9]+$`, g.Username); matched {
		account, err = uc.repo.FindByPhone(ctx, g.Username)
	} else {
		account, err = uc.repo.FindByUsername(ctx, g.Username)
	}

	if err != nil {
		if errors.IsNotFound(err) {
			return nil, apierr.NewBadRequest("account or password not match", "1003")
		}
		return nil, err
	}

	password := []byte(g.Password)
	storedPassword := []byte(account.Password)
	err = bcrypt.CompareHashAndPassword(storedPassword, password)
	if err != nil {
		return nil, apierr.NewBadRequest("account or password not match", "1003")
	}

	uc.log.WithContext(ctx).Infow("login_success", account.Username)
	return account, nil
}

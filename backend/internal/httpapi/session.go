package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"riso-clube-checkout/internal/auth"
)

const (
	sessionPath   = "/api/auth/session"
	sessionCookie = "riso_session"
)

type loginBody struct {
	Email    string `json:"email" format:"email" maxLength:"254" doc:"E-mail da conta." example:"demo@example.com"`
	Password string `json:"password" format:"password" minLength:"1" maxLength:"128" doc:"Senha da conta, com até 128 bytes."`
}

type sessionInput struct {
	Token string `cookie:"riso_session" required:"false" hidden:"true"`
}

type loginOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie" doc:"Cookie necessário para acessar a sessão."`
	Body      auth.User
}

type logoutOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie" doc:"Limpa o cookie da sessão."`
}

func registerSessionRoutes(api huma.API, sessions *auth.Service, publicOrigin string) {
	secure := strings.HasPrefix(publicOrigin, "https://")
	crossOrigin := http.NewCrossOriginProtection()
	noStore := func(ctx huma.Context, next func(huma.Context)) {
		ctx.SetHeader("Cache-Control", "no-store")
		next(ctx)
	}
	checkOrigin := func(ctx huma.Context, next func(huma.Context)) {
		r, _ := humago.Unwrap(ctx)
		origin := r.Header.Get("Origin")
		if (origin != "" && origin != publicOrigin) || crossOrigin.Check(r) != nil {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "Origem da requisição não permitida.")
			return
		}
		next(ctx)
	}
	requireJSON := func(ctx huma.Context, next func(huma.Context)) {
		mediaType, _, err := mime.ParseMediaType(ctx.Header("Content-Type"))
		if err != nil || mediaType != "application/json" {
			_ = huma.WriteErr(api, ctx, http.StatusUnsupportedMediaType, "Envie o corpo como application/json.")
			return
		}
		next(ctx)
	}

	api.OpenAPI().Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"sessionCookie": {Type: "apiKey", In: "cookie", Name: sessionCookie},
	}
	huma.Register(api, huma.Operation{
		OperationID:      "login",
		Method:           http.MethodPost,
		Path:             sessionPath,
		Summary:          "Iniciar sessão",
		Description:      "Valida e-mail e senha e devolve o cookie de sessão com validade de 12 horas.",
		Tags:             []string{"Autenticação"},
		MaxBodyBytes:     4 << 10,
		SkipValidateBody: true,
		Errors:           []int{400, 401, 403, 406, 408, 413, 415, 422, 429, 500},
		Middlewares:      huma.Middlewares{noStore, checkOrigin, requireJSON},
	}, func(ctx context.Context, input *struct {
		RawBody []byte `contentType:"application/json"`
	}) (*loginOutput, error) {
		// Decodifica sem usar os erros de validação do Huma, que podem refletir o corpo com a senha.
		var body loginBody
		decoder := json.NewDecoder(bytes.NewReader(input.RawBody))
		decoder.DisallowUnknownFields()
		if !json.Valid(input.RawBody) || decoder.Decode(&body) != nil {
			return nil, huma.Error400BadRequest("Envie um objeto JSON com e-mail e senha.")
		}
		user, token, err := sessions.Login(ctx, body.Email, body.Password)
		if err != nil {
			return nil, sessionError(err)
		}
		return &loginOutput{
			SetCookie: newSessionCookie(token, int(auth.SessionTTL/time.Second), secure),
			Body:      user,
		}, nil
	})
	api.OpenAPI().Paths[sessionPath].Post.RequestBody.Content["application/json"].Schema =
		huma.SchemaFromType(api.OpenAPI().Components.Schemas, reflect.TypeFor[loginBody]())

	huma.Register(api, huma.Operation{
		OperationID: "getSession",
		Method:      http.MethodGet,
		Path:        sessionPath,
		Summary:     "Consultar a conta da sessão atual",
		Tags:        []string{"Autenticação"},
		Security:    []map[string][]string{{"sessionCookie": {}}},
		Errors:      []int{401, 406, 500},
		Middlewares: huma.Middlewares{noStore},
	}, func(ctx context.Context, input *sessionInput) (*struct{ Body auth.User }, error) {
		user, err := sessions.CurrentUser(ctx, input.Token)
		if err != nil {
			return nil, sessionError(err)
		}
		return &struct{ Body auth.User }{Body: user}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "logout",
		Method:        http.MethodDelete,
		Path:          sessionPath,
		Summary:       "Encerrar sessão",
		Description:   "Revoga a sessão, se existir, e remove o cookie. Repetir a operação retorna 204.",
		Tags:          []string{"Autenticação"},
		DefaultStatus: http.StatusNoContent,
		Security:      []map[string][]string{{"sessionCookie": {}}, {}},
		Errors:        []int{403, 500},
		Middlewares:   huma.Middlewares{noStore, checkOrigin},
	}, func(ctx context.Context, input *sessionInput) (*logoutOutput, error) {
		if err := sessions.Logout(ctx, input.Token); err != nil {
			return nil, sessionError(err)
		}
		return &logoutOutput{SetCookie: newSessionCookie("", -1, secure)}, nil
	})
}

func newSessionCookie(token string, maxAge int, secure bool) http.Cookie {
	return http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", MaxAge: maxAge,
		Secure: secure, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}
}

func sessionError(err error) error {
	switch {
	case errors.Is(err, auth.ErrInvalidInput):
		return huma.Error422UnprocessableEntity("Informe um e-mail e uma senha válidos.")
	case errors.Is(err, auth.ErrUnauthorized):
		return huma.Error401Unauthorized("Credenciais ou sessão inválidas.")
	case errors.Is(err, auth.ErrBusy):
		return huma.Error429TooManyRequests("Autenticação ocupada. Tente novamente.")
	default:
		return huma.Error500InternalServerError("Não foi possível acessar a sessão.")
	}
}

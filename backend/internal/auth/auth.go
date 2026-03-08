package auth

import (
    "crypto/hmac"
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "hash/fnv"
    "strconv"
    "strings"
    "sync"
    "time"

    "github.com/gin-gonic/gin"
)

type LoginByCodeRequest struct {
    Target string `json:"target"`
    Code   string `json:"code"`
}

type RefreshTokenRequest struct {
    RefreshToken string `json:"refresh_token"`
}

type LogoutRequest struct {
    RefreshToken string `json:"refresh_token"`
}

type LoginResult struct {
    AccessToken  string      `json:"access_token"`
    RefreshToken string      `json:"refresh_token"`
    User         CurrentUser `json:"user"`
}

const ContextUserKey = "current_user"

const (
    defaultJWTSecret             = "nuoying-demo-secret"
    defaultJWTIssuer             = "nuoying-ai"
    defaultAccessTokenTTLSecond  = int64(7200)
    defaultRefreshTokenTTLSecond = int64(2592000)
    RoleCustomer                 = "customer"
    RoleAdmin                    = "admin"
)

type CurrentUser struct {
    ID       int64  `json:"id"`
    Nickname string `json:"nickname"`
    Mobile   string `json:"mobile,omitempty"`
    Email    string `json:"email,omitempty"`
    Role     string `json:"role"`
}

type runtimeAuthConfig struct {
    JWTSecret             string
    JWTIssuer             string
    AccessTokenTTLSeconds int64
}

type accessTokenClaims struct {
    Subject  int64  `json:"sub"`
    Nickname string `json:"nickname,omitempty"`
    Mobile   string `json:"mobile,omitempty"`
    Email    string `json:"email,omitempty"`
    Role     string `json:"role,omitempty"`
    Target   string `json:"target,omitempty"`
    Issuer   string `json:"iss"`
    IssuedAt int64  `json:"iat"`
    Expires  int64  `json:"exp"`
}

type refreshSession struct {
    User      CurrentUser
    ExpiresAt time.Time
}

var authConfig = runtimeAuthConfig{
    JWTSecret:             defaultJWTSecret,
    JWTIssuer:             defaultJWTIssuer,
    AccessTokenTTLSeconds: defaultAccessTokenTTLSecond,
}

var (
    refreshMu       sync.Mutex
    refreshSessions = make(map[string]refreshSession)
)

func Init(secret, issuer string, accessTokenTTLSeconds int64) {
    if strings.TrimSpace(secret) != "" {
        authConfig.JWTSecret = strings.TrimSpace(secret)
    }
    if strings.TrimSpace(issuer) != "" {
        authConfig.JWTIssuer = strings.TrimSpace(issuer)
    }
    if accessTokenTTLSeconds > 0 {
        authConfig.AccessTokenTTLSeconds = accessTokenTTLSeconds
    }
}

func LoginByCode(req LoginByCodeRequest) (LoginResult, error) {
    target := strings.TrimSpace(req.Target)
    if target == "" {
        return LoginResult{}, fmt.Errorf("target is required")
    }
    if strings.TrimSpace(req.Code) == "" {
        return LoginResult{}, fmt.Errorf("code is required")
    }

    userID := ResolveLoginUserID(target)
    user := ResolveCurrentUserWithRole(userID, target, "")
    return issueLoginResult(user)
}

func RefreshByToken(req RefreshTokenRequest) (LoginResult, error) {
    refreshToken := strings.TrimSpace(req.RefreshToken)
    if refreshToken == "" {
        return LoginResult{}, fmt.Errorf("refresh_token is required")
    }

    refreshMu.Lock()
    session, ok := refreshSessions[refreshToken]
    if !ok {
        refreshMu.Unlock()
        return LoginResult{}, fmt.Errorf("refresh token not found")
    }
    if time.Now().After(session.ExpiresAt) {
        delete(refreshSessions, refreshToken)
        refreshMu.Unlock()
        return LoginResult{}, fmt.Errorf("refresh token expired")
    }
    delete(refreshSessions, refreshToken)
    refreshMu.Unlock()

    return issueLoginResult(session.User)
}

func Logout(req LogoutRequest) error {
    refreshToken := strings.TrimSpace(req.RefreshToken)
    if refreshToken == "" {
        return nil
    }

    refreshMu.Lock()
    defer refreshMu.Unlock()
    delete(refreshSessions, refreshToken)
    return nil
}

func IssueAccessToken(user CurrentUser) (string, error) {
    now := time.Now()
    claims := accessTokenClaims{
        Subject:  user.ID,
        Nickname: strings.TrimSpace(user.Nickname),
        Mobile:   strings.TrimSpace(user.Mobile),
        Email:    strings.TrimSpace(user.Email),
        Role:     NormalizeRole(user.Role),
        Issuer:   authConfig.JWTIssuer,
        IssuedAt: now.Unix(),
        Expires:  now.Add(time.Duration(authConfig.AccessTokenTTLSeconds) * time.Second).Unix(),
    }
    if claims.Email != "" {
        claims.Target = claims.Email
    } else {
        claims.Target = claims.Mobile
    }
    return issueSignedToken(claims)
}

func ParseAccessToken(raw string) (CurrentUser, error) {
    token := strings.TrimSpace(raw)
    if token == "" {
        return CurrentUser{}, fmt.Errorf("token is required")
    }

    parts := strings.Split(token, ".")
    if len(parts) != 3 {
        return CurrentUser{}, fmt.Errorf("invalid token format")
    }

    signingInput := parts[0] + "." + parts[1]
    expected := signString(signingInput)
    if !hmac.Equal([]byte(parts[2]), []byte(expected)) {
        return CurrentUser{}, fmt.Errorf("invalid token signature")
    }

    payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
    if err != nil {
        return CurrentUser{}, fmt.Errorf("invalid token payload")
    }

    var claims accessTokenClaims
    if err := json.Unmarshal(payloadBytes, &claims); err != nil {
        return CurrentUser{}, fmt.Errorf("invalid token claims")
    }

    if claims.Subject <= 0 {
        return CurrentUser{}, fmt.Errorf("invalid token subject")
    }
    if claims.Issuer != "" && authConfig.JWTIssuer != "" && claims.Issuer != authConfig.JWTIssuer {
        return CurrentUser{}, fmt.Errorf("invalid token issuer")
    }
    if claims.Expires > 0 && time.Now().Unix() >= claims.Expires {
        return CurrentUser{}, fmt.Errorf("token expired")
    }

    user := CurrentUser{
        ID:       claims.Subject,
        Nickname: strings.TrimSpace(claims.Nickname),
        Mobile:   strings.TrimSpace(claims.Mobile),
        Email:    strings.TrimSpace(claims.Email),
        Role:     NormalizeRole(claims.Role),
    }
    if user.Nickname == "" {
        user = ResolveCurrentUserWithRole(user.ID, claims.Target, claims.Role)
    }
    return user, nil
}

func ExtractBearerToken(raw string) string {
    value := strings.TrimSpace(raw)
    if value == "" {
        return ""
    }
    if !strings.HasPrefix(strings.ToLower(value), "bearer ") {
        return ""
    }
    return strings.TrimSpace(value[7:])
}

func GetCurrentUser() CurrentUser {
    return CurrentUser{
        ID:       1,
        Nickname: "??????",
        Mobile:   "13800000000",
        Role:     RoleCustomer,
    }
}

func ResolveLoginUserID(target string) int64 {
    normalized := strings.ToLower(strings.TrimSpace(target))
    if normalized == "" {
        return 1
    }
    hasher := fnv.New64a()
    _, _ = hasher.Write([]byte(normalized))
    return int64(hasher.Sum64()%900000000) + 1000
}

func ResolveCurrentUser(userID int64, target string) CurrentUser {
    return ResolveCurrentUserWithRole(userID, target, "")
}

func ResolveCurrentUserWithRole(userID int64, target, role string) CurrentUser {
    normalizedTarget := strings.TrimSpace(target)
    if userID <= 0 {
        userID = 1
    }

    user := CurrentUser{
        ID:       userID,
        Nickname: fmt.Sprintf("????%04d", userID%10000),
        Role:     resolveRole(normalizedTarget, role),
    }
    if strings.Contains(normalizedTarget, "@") {
        user.Email = normalizedTarget
    } else if normalizedTarget != "" {
        user.Mobile = normalizedTarget
    }

    if normalizedTarget != "" {
        user.Nickname = buildNickname(normalizedTarget)
    }
    if userID == 1 && normalizedTarget == "" && NormalizeRole(role) != RoleAdmin {
        return GetCurrentUser()
    }
    return user
}

func NormalizeRole(raw string) string {
    if strings.EqualFold(strings.TrimSpace(raw), RoleAdmin) {
        return RoleAdmin
    }
    return RoleCustomer
}

func IsAdmin(user CurrentUser) bool {
    return NormalizeRole(user.Role) == RoleAdmin
}

func ScopedUserID(user CurrentUser) int64 {
    if IsAdmin(user) {
        return 0
    }
    if user.ID <= 0 {
        return 1
    }
    return user.ID
}

func ParseDemoUserID(raw string) int64 {
    if strings.TrimSpace(raw) == "" {
        return 1
    }
    value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
    if err != nil || value <= 0 {
        return 1
    }
    return value
}

func WithCurrentUser(ctx *gin.Context, user CurrentUser) {
    ctx.Set(ContextUserKey, user)
}

func CurrentUserFromContext(ctx *gin.Context) CurrentUser {
    if ctx == nil {
        return GetCurrentUser()
    }
    if value, ok := ctx.Get(ContextUserKey); ok {
        if user, ok := value.(CurrentUser); ok {
            return user
        }
    }
    return GetCurrentUser()
}

func buildNickname(target string) string {
    cleaned := strings.TrimSpace(target)
    if cleaned == "" {
        return "??????"
    }
    if strings.Contains(cleaned, "@") {
        name := strings.Split(cleaned, "@")[0]
        if name == "" {
            return "????"
        }
        if len([]rune(name)) > 12 {
            return string([]rune(name)[:12])
        }
        return name
    }
    if len(cleaned) >= 4 {
        return "??" + cleaned[len(cleaned)-4:]
    }
    return "??" + cleaned
}

func resolveRole(target, explicit string) string {
    if NormalizeRole(explicit) == RoleAdmin {
        return RoleAdmin
    }
    lowered := strings.ToLower(strings.TrimSpace(target))
    if strings.Contains(lowered, "admin") || strings.HasSuffix(lowered, "@nuoying.ai") {
        return RoleAdmin
    }
    return RoleCustomer
}

func issueLoginResult(user CurrentUser) (LoginResult, error) {
    accessToken, err := IssueAccessToken(user)
    if err != nil {
        return LoginResult{}, err
    }
    refreshToken, err := issueRefreshTokenForUser(user)
    if err != nil {
        return LoginResult{}, err
    }
    return LoginResult{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        User:         user,
    }, nil
}

func issueSignedToken(claims accessTokenClaims) (string, error) {
    headerBytes, err := json.Marshal(map[string]string{
        "alg": "HS256",
        "typ": "JWT",
    })
    if err != nil {
        return "", err
    }
    payloadBytes, err := json.Marshal(claims)
    if err != nil {
        return "", err
    }

    header := base64.RawURLEncoding.EncodeToString(headerBytes)
    payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
    signingInput := header + "." + payload
    signature := signString(signingInput)
    return signingInput + "." + signature, nil
}

func issueRefreshTokenForUser(user CurrentUser) (string, error) {
    payload := make([]byte, 24)
    if _, err := rand.Read(payload); err != nil {
        return "", err
    }
    token := "rft_" + hex.EncodeToString(payload)

    refreshMu.Lock()
    refreshSessions[token] = refreshSession{
        User:      user,
        ExpiresAt: time.Now().Add(time.Duration(defaultRefreshTokenTTLSecond) * time.Second),
    }
    refreshMu.Unlock()
    return token, nil
}

func signString(value string) string {
    mac := hmac.New(sha256.New, []byte(authConfig.JWTSecret))
    _, _ = mac.Write([]byte(value))
    return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

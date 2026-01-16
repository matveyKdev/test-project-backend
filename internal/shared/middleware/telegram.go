package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

var (
	ErrInvalidInitData  = errors.New("invalid init data")
	ErrInvalidSignature = errors.New("invalid signature")
)

type InitData struct {
	UserID   int64
	AuthDate int64
}

func ValidateInitData(initData, botToken string) (InitData, error) {
	values, err := url.ParseQuery(initData)
	if err != nil {
		return InitData{}, ErrInvalidInitData
	}

	hash := values.Get("hash")
	if hash == "" {
		return InitData{}, ErrInvalidInitData
	}
	values.Del("hash")

	pairs := make([]string, 0, len(values))
	raw := make(map[string]string, len(values))
	for key, vals := range values {
		if len(vals) == 0 {
			continue
		}
		raw[key] = vals[0]
		pairs = append(pairs, key+"="+vals[0])
	}

	sort.Strings(pairs)
	dataCheck := strings.Join(pairs, "\n")

	secret := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secret.Write([]byte(botToken))
	secretKey := secret.Sum(nil)

	hashCheck := hmac.New(sha256.New, secretKey)
	_, _ = hashCheck.Write([]byte(dataCheck))
	expected := hex.EncodeToString(hashCheck.Sum(nil))

	if !hmac.Equal([]byte(expected), []byte(hash)) {
		return InitData{}, ErrInvalidSignature
	}

	var authDate int64
	if rawDate, ok := raw["auth_date"]; ok {
		parsedDate, err := strconv.ParseInt(rawDate, 10, 64)
		if err != nil {
			return InitData{}, ErrInvalidInitData
		}
		authDate = parsedDate
	}

	var userID int64
	if rawUser, ok := raw["user"]; ok {
		var parsed struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal([]byte(rawUser), &parsed); err != nil {
			return InitData{}, ErrInvalidInitData
		}
		userID = parsed.ID
	}

	return InitData{UserID: userID, AuthDate: authDate}, nil
}
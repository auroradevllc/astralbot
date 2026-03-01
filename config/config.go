package config

import (
	"github.com/spf13/viper"
	"time"
)

var _ Provider = (*ViperProvider)(nil)

type ViperProvider struct {
	*viper.Viper
}

func (v *ViperProvider) Sub(key string) Provider {
	return &ViperProvider{Viper: v.Viper.Sub(key)}
}

func (v *ViperProvider) UnmarshalKey(key string, rawVal interface{}) error {
	return v.Viper.UnmarshalKey(key, rawVal)
}

type Unmarshaller interface {
	UnmarshalKey(key string, rawVal interface{}) error
}

type Provider interface {
	Unmarshaller
	Get(key string) interface{}
	GetString(key string) string
	GetBool(key string) bool
	GetInt(key string) int
	GetInt32(key string) int32
	GetInt64(key string) int64
	GetFloat64(key string) float64
	GetTime(key string) time.Time
	GetDuration(key string) time.Duration
	GetIntSlice(key string) []int
	GetStringSlice(key string) []string
	Sub(key string) Provider
}

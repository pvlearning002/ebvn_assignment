package config

import (
	"github.com/kelseyhightower/envconfig"
)

/* General Config */

type Config struct {
	AppPort               int    `default:"8080" envconfig:"APP_PORT"`
	AppName               string `default:"MyApp" envconfig:"APP_NAME"`
	PasswordLengthDefault int    `default:"12" envconfig:"PASSWORD_LENGTH_DEFAULT"`
	KeycodeLengthDefault  int    `default:"7" envconfig:"KEYCODE_LENGTH_DEFAULT"`
	Dash                  string `default:"-" envconfig:"DASH"`
	PasswordTitle         string `default:"Password" envconfig:"PASSWORD_TITLE"`
	KeyTitle              string `default:"key" envconfig:"KEY_TITLE"`
	StringEmpty           string `default:"" envconfig:"STRING_EMPTY"`
	StringSpace           string `default:" " envconfig:"STRING_SPACE"`
	RedisExpiredTime      int    `default:"3600" envconfig:"REDIS_EXPIRED_TIME"`
	LogLevel              string `default:"info" envconfig:"LOG_LEVEL"`
	InstanceID            string `default:"" envconfig:"INSTANCE_ID"`
	Hostname              string `default:"localhost:8080" envconfig:"APP_HOSTNAME"`
	BasePath              string `default:"/" envconfig:"APP_BASEPATH"`
	PrivateKeyPath        string `default:"./private.pem" envconfig:"PRIVATE_KEY_PATH"`
	PublicKeyPath         string `default:"./public.pem" envconfig:"PUBLIC_KEY_PATH"`
	TokenExpirationHours  int    `default:"24" envconfig:"TOKEN_EXPIRATION_HOURS"`
	AuthorizationHeader   string `default:"Authorization" envconfig:"AUTHORIZATION_HEADER"`
	ClaimsKey             string `default:"claims" envconfig:"CLAIMS_KEY"`
	UserIDKey             string `default:"sub" envconfig:"USER_ID_KEY"`
	UserOrderKey          string `default:"order" envconfig:"USER_ORDER_KEY"`
	AuthHeaderPrefix      string `default:"Bearer" envconfig:"AUTH_HEADER_PREFIX"`
	MigrationPath         string `default:"file://./migrations" envconfig:"MIGRATION_PATH"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}
	err := envconfig.Process("config", cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func CreateNewConfig() *Config {
	cfg, err := NewConfig()
	if err != nil {
		panic(err)
	}
	return cfg
}

/* Status Config */

type ConfigStatus struct {
	StatusOK string `default:"OK" envconfig:"STATUS_OK"`
}

func NewConfigStatus() (*ConfigStatus, error) {
	cfg := &ConfigStatus{}
	err := envconfig.Process("config_status", cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func CreateNewConfigStatus() *ConfigStatus {
	cfg, err := NewConfigStatus()
	if err != nil {
		panic(err)
	}
	return cfg
}

/* Status API Paths */
type ConfigPaths struct {
	PathSwagger               string `default:"/swagger/*any" envconfig:"PATH_GET_GEN_PASS_SWAGGER"`
	PathGetGenPass            string `default:"/genpass" envconfig:"PATH_GET_GEN_PASS"`
	PathGetHealthCheck        string `default:"/health" envconfig:"PATH_GET_HEALTH_CHECK"`
	PathPostShortenURL        string `default:"/v1/links/shorten" envconfig:"PATH_POST_SHORTEN_URL"`
	PathGetURL                string `default:"/v1/links/redirect/:code" envconfig:"PATH_GET_URL"`
	PathPostUserRegister      string `default:"/v1/users/register" envconfig:"PATH_POST_USER_REGISTER"`
	PathPostUserLogin         string `default:"/v1/users/login" envconfig:"PATH_POST_USER_LOGIN"`
	PathGetSelfInfo           string `default:"/v1/users/selfinfo" envconfig:"PATH_GET_SELF_INFO"`
	PathPostBookmarkCreate    string `default:"/v1/bookmarks" envconfig:"PATH_POST_BOOKMARK_CREATE"`
	PathGetBookmarkListPaging string `default:"/v1/bookmarks_list" envconfig:"PATH_POST_BOOKMARK_LIST"`
}

func NewConfigPaths() (*ConfigPaths, error) {
	cfg := &ConfigPaths{}
	err := envconfig.Process("config_paths", cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func CreateNewConfigPaths() *ConfigPaths {
	cfg, err := NewConfigPaths()
	if err != nil {
		panic(err)
	}
	return cfg
}

/* Error Config */
type ConfigError struct {
	ErrorTitle                          string `default:"Error" envconfig:"ERROR_TITLE"`
	ErrorDBTitle                        string `default:"Error DB" envconfig:"ERROR_DB_TITLE"`
	ErrorInternalServer                 string `default:"Internal Server Error" envconfig:"ERROR_INTERNAL_SERVER"`
	ErrorInvalidInput                   string `default:"Invalid input" envconfig:"ERROR_INVALID_INPUT"`
	ErrorRedisConnection                string `default:"Redis connection error" envconfig:"ERROR_REDIS_CONNECTION"`
	ErrorNotFound                       string `default:"Not Found" envconfig:"ERROR_NOT_FOUND"`
	ErrorLengthZero                     string `default:"Length of string must be greater than 0" envconfig:"ERROR_LENGTH_ZERO"`
	ErrorInvalidCode                    string `default:"Invalid code" envconfig:"ERROR_INVALID_CODE"`
	ErrorUrlNotFound                    string `default:"URL not found" envconfig:"ERROR_URL_NOT_FOUND"`
	ErrorProcessing                     string `default:"Processing Error" envconfig:"ERROR_PROCESSING"`
	ErrorRedisKeyNotFound               string `default:"Redis key not found" envconfig:"ERROR_REDIS_KEY_NOT_FOUND"`
	ErrorHashFailed                     string `default:"Hashing failed" envconfig:"ERROR_HASH_FAILED"`
	ErrorHashCompareFailed              string `default:"Hash comparison failed" envconfig:"ERROR_HASH_COMPARE_FAILED"`
	ErrorDBNotDefined                   string `default:"Database error not defined" envconfig:"ERROR_DB_NOT_DEFINED"`
	ErrorDBNotFromDB                    string `default:"This issue is not from the database" envconfig:"ERROR_DB_NOT_FROM_DB"`
	ErrorDBUsernameExists               string `default:"username already exists" envconfig:"ERROR_DB_USERNAME_EXISTS"`
	ErrorDBEmailExists                  string `default:"email already exists" envconfig:"ERROR_DB_EMAIL_EXISTS"`
	ErrorDBRecordNotFound               string `default:"record not found" envconfig:"ERROR_DB_RECORD_NOT_FOUND"`
	ErrorDBDuplicateKeyValue            string `default:"duplicate key value violates unique constraint" envconfig:"ERROR_DB_DUPLICATE_KEY_VALUE"`
	ErrorDBBookmarksUserIdUrlKey        string `default:"bookmarks_user_id_url_key" envconfig:"ERROR_DB_BOOKMARKS_USER_ID_URL_KEY"`
	ErrorDBMsgDuplicateKeyValueBookmark string `default:"This link is exist" envconfig:"ERROR_DB_MSG_DUPLICATE_KEY_VALUE_BOOKMARK"`
	ErrorWrongPassword                  string `default:"Wrong password" envconfig:"ERROR_WRONG_PASSWORD"`
	ErrorInvalidUsernameOrPassword      string `default:"Invalid username or password" envconfig:"ERROR_INVALID_USERNAME_OR_PASSWORD"`
	ErrorJWTInvalid                     string `default:"Invalid JWT token" envconfig:"ERROR_JWT_INVALID"`
	ErrorInvalidToken                   string `default:"Invalid token" envconfig:"ERROR_INVALID_TOKEN"`
	ErrorJWTExpired                     string `default:"JWT token has expired" envconfig:"ERROR_JWT_EXPIRED"`
	ErrorAuthHeaderMissing              string `default:"Authorization header is missing" envconfig:"ERROR_AUTH_HEADER_MISSING"`
	ErrorInvalidTokenFormat             string `default:"Invalid token format" envconfig:"ERROR_INVALID_TOKEN_FORMAT"`
	ErrorUserNotFound                   string `default:"User not found" envconfig:"ERROR_USER_NOT_FOUND"`
}

func NewConfigError() (*ConfigError, error) {
	cfg := &ConfigError{}
	err := envconfig.Process("config_error", cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func CreateNewConfigError() *ConfigError {
	cfg, err := NewConfigError()
	if err != nil {
		panic(err)
	}
	return cfg
}

/* Health Check Config */
type ConfigHealthCheck struct {
	BookmarkService string `default:"bookmark_service" envconfig:"BOOKMARK_SERVICE"`
}

func NewConfigHealthCheck() (*ConfigHealthCheck, error) {
	cfg := &ConfigHealthCheck{}
	err := envconfig.Process("config_health_check", cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func CreateNewConfigHealthCheck() *ConfigHealthCheck {
	cfg, err := NewConfigHealthCheck()
	if err != nil {
		panic(err)
	}
	return cfg
}

/* Parameter Config */
type ConfigParameter struct {
	Code string `default:"code" envconfig:"CODE"`
}

func NewConfigParameter() (*ConfigParameter, error) {
	cfg := &ConfigParameter{}
	err := envconfig.Process("config_parameter", cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func CreateNewConfigParameter() *ConfigParameter {
	cfg, err := NewConfigParameter()
	if err != nil {
		panic(err)
	}
	return cfg
}

type ConfigRedis struct {
	Address  string `default:"localhost:6379" envconfig:"REDIS_ADDRESS"`
	Password string `default:"" envconfig:"REDIS_PASSWORD"`
	DB       int    `default:"0" envconfig:"REDIS_DB"`
}

func NewConfigRedis() (*ConfigRedis, error) {
	cfg := &ConfigRedis{}
	err := envconfig.Process("config_redis", cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func CreateNewConfigRedis() *ConfigRedis {
	cfg, err := NewConfigRedis()
	if err != nil {
		panic(err)
	}
	return cfg
}

type ConfigPostgres struct {
	Host            string `default:"localhost" envconfig:"DB_POSTGRES_HOST"`
	User            string `default:"admin" envconfig:"DB_POSTGRES_USER"`
	Password        string `default:"admin" envconfig:"DB_POSTGRES_PASSWORD"`
	DBName          string `default:"bookmark" envconfig:"DB_POSTGRES_DBNAME"`
	Port            int    `default:"5432" envconfig:"DB_POSTGRES_PORT"`
	SSLMode         string `default:"disable" envconfig:"DB_POSTGRES_SSLMODE"`
	Timezone        string `default:"UTC" envconfig:"DB_POSTGRES_TIMEZONE"`
	AdminUsername   string `default:"admin" envconfig:"ADMIN_USERNAME"`
	AdminPassword   string `default:"admin" envconfig:"ADMIN_PASSWORD"`
	AdminEmail      string `default:"admin@example.com" envconfig:"ADMIN_EMAIL"`
	AdminFirstname  string `default:"John" envconfig:"Admin_Firstname"`
	AdminMiddlename string `default:"Frank" envconfig:"Admin_MiddleName"`
	AdminLastname   string `default:"Kenedy" envconfig:"Admin_Lastname"`
}

func NewConfigPostgres() (*ConfigPostgres, error) {
	cfg := &ConfigPostgres{}
	err := envconfig.Process("config_postgres", cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func CreateNewConfigPostgres() *ConfigPostgres {
	cfg, err := NewConfigPostgres()
	if err != nil {
		panic(err)
	}
	return cfg
}

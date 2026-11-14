package objectstore

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
)

const (
	DefaultBucket = "boogle-datalake"
	DefaultRegion = "garage"
)

const (
	bucketVariable    = "OBJECT_STORE_BUCKET"
	regionVariable    = "OBJECT_STORE_REGION"
	accessKeyVariable = "OBJECT_STORE_ACCESS_KEY"
	secretKeyVariable = "OBJECT_STORE_SECRET_KEY"
)

var ErrMissingCredentials = errors.New("the object store needs " + accessKeyVariable + " and " + secretKeyVariable)

// Config locates the S3 bucket that holds the books. Endpoint is the base URL of the S3 API, such
// as http://garage:3900; the bucket is always addressed in the path, never as a subdomain.
type Config struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
}

// ConfigFromEnvironment completes the endpoint with OBJECT_STORE_BUCKET, OBJECT_STORE_REGION,
// OBJECT_STORE_ACCESS_KEY and OBJECT_STORE_SECRET_KEY; the bucket and the region have defaults,
// the credentials do not.
func ConfigFromEnvironment(endpoint string) Config {
	return Config{
		Endpoint:  endpoint,
		Bucket:    environmentOr(bucketVariable, DefaultBucket),
		Region:    environmentOr(regionVariable, DefaultRegion),
		AccessKey: strings.TrimSpace(os.Getenv(accessKeyVariable)),
		SecretKey: strings.TrimSpace(os.Getenv(secretKeyVariable)),
	}
}

func (config Config) validate() error {
	endpoint, err := url.Parse(config.Endpoint)
	if err != nil || endpoint.Host == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") {
		return fmt.Errorf("object store endpoint must be an http(s) URL, got %q", config.Endpoint)
	}
	if config.Bucket == "" || config.Region == "" {
		return errors.New("object store bucket and region must not be empty")
	}
	if config.AccessKey == "" || config.SecretKey == "" {
		return ErrMissingCredentials
	}
	return nil
}

func environmentOr(name string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

package apsloader

import (
	"context"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/cirius-go/common"
)

// APSProvider represents the AWS parameter store service.
type APSProvider interface {
	// GetParametersByPath retrieves parameters by path from AWS parameter store.
	GetParametersByPath(ctx context.Context, params *ssm.GetParametersByPathInput, optFns ...func(*ssm.Options)) (*ssm.GetParametersByPathOutput, error)
}

// New creates an EnvLoader that loads environment variables
// from AWS parameter store using the provided APSProvider.
func New(rootPath string, apsProvider APSProvider) common.EnvLoader {
	return func(ctx context.Context) error {
		apsRootPath := os.Getenv(rootPath)
		if apsRootPath == "" {
			return nil
		}
		return PreloadAPSSecrets(ctx, apsProvider, apsRootPath, nil)
	}
}

// PreloadAPSSecrets loads secrets from AWS parameter store into process environment variables.
//
// NOTE:
//
//   - ssm is encrypted via AWS KMS. So role of running process need to have "allow KMS:decryption" policy.
//   - nextToken is used for pagination, pass nil for the first call.
func PreloadAPSSecrets(ctx context.Context, apsProvider APSProvider, path string, nextToken *string) error {
	getParamsRes, err := apsProvider.GetParametersByPath(ctx, &ssm.GetParametersByPathInput{
		Path:           aws.String(path),
		Recursive:      aws.Bool(true),
		WithDecryption: aws.Bool(true),
		NextToken:      nextToken,
	})
	if err != nil {
		return err
	}
	for _, param := range getParamsRes.Parameters {
		paramName := strings.Replace(*param.Name, path, "", 1)
		paramName = strings.TrimPrefix(paramName, "/")
		os.Setenv(strings.ToUpper(paramName), *param.Value)
	}
	if getParamsRes.NextToken != nil {
		return PreloadAPSSecrets(ctx, apsProvider, path, getParamsRes.NextToken)
	}
	return nil
}

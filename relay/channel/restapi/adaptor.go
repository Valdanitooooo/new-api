package restapi

import (
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/relay/channel"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/types"

	"github.com/gin-gonic/gin"
)

type Adaptor struct {
	ChannelType int
}

func (a *Adaptor) Init(info *relaycommon.RelayInfo) {
	a.ChannelType = info.ChannelType
}

// GetRequestURL returns the upstream URL by combining the channel base URL
// with the remaining request path after stripping the proxy prefix and model name.
//
// Two usage patterns:
//   1. Explicit proxy mode:
//      - Base URL is a host: http://api.example.com
//        Request: /v1/proxy/{model_name}/users  ->  http://api.example.com/users
//
//   2. Transparent proxy mode (called from NoRoute):
//      - Base URL contains full path template with {model}:
//        http://api.example.com/v3/blacklist/{model}
//        Request: /v3/blacklist/{model_name}  ->  http://api.example.com/v3/blacklist/{model_name}
//      OR:
//      - Base URL is http://api.example.com
//        Request: /users  ->  http://api.example.com/users
func (a *Adaptor) GetRequestURL(info *relaycommon.RelayInfo) (string, error) {
	baseURL := info.ChannelBaseUrl
	// Replace {model} placeholder with the upstream model name
	baseURL = strings.Replace(baseURL, "{model}", info.UpstreamModelName, -1)

	upstreamPath := info.RequestURLPath
	proxyPrefix := "/v1/proxy/"
	if strings.HasPrefix(upstreamPath, proxyPrefix) {
		rest := strings.TrimPrefix(upstreamPath, proxyPrefix)
		// Strip the model name segment: /v1/proxy/{model_name}/api/users -> /api/users
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) == 2 && parts[1] != "" {
			upstreamPath = "/" + parts[1]
		} else {
			// After stripping model name, there's no more path
			upstreamPath = ""
		}
	}

	// If baseURL already ends with a slash and upstreamPath starts with a slash,
	// avoid double slash by trimming
	baseURL = strings.TrimRight(baseURL, "/")
	if upstreamPath != "" && !strings.HasPrefix(upstreamPath, "/") {
		upstreamPath = "/" + upstreamPath
	}
	return baseURL + upstreamPath, nil
}

func (a *Adaptor) SetupRequestHeader(c *gin.Context, header *http.Header, info *relaycommon.RelayInfo) error {
	channel.SetupApiRequestHeader(info, c, header)
	header.Set("Authorization", "Bearer "+info.ApiKey)
	return nil
}

func (a *Adaptor) ConvertOpenAIRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.GeneralOpenAIRequest) (any, error) {
	return request, nil
}

func (a *Adaptor) ConvertRerankRequest(c *gin.Context, relayMode int, request dto.RerankRequest) (any, error) {
	return request, nil
}

func (a *Adaptor) ConvertEmbeddingRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.EmbeddingRequest) (any, error) {
	return request, nil
}

func (a *Adaptor) ConvertAudioRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.AudioRequest) (io.Reader, error) {
	return nil, nil
}

func (a *Adaptor) ConvertImageRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.ImageRequest) (any, error) {
	return request, nil
}

func (a *Adaptor) ConvertOpenAIResponsesRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.OpenAIResponsesRequest) (any, error) {
	return request, nil
}

func (a *Adaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, requestBody io.Reader) (any, error) {
	return channel.DoApiRequest(a, c, info, requestBody)
}

// DoResponse copies the upstream response directly back to the client.
// For REST API proxy, we return the response as-is without any parsing.
func (a *Adaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (usage any, err *types.NewAPIError) {
	// Copy all response headers
	for k, v := range resp.Header {
		for _, vv := range v {
			c.Header(k, vv)
		}
	}
	c.Status(resp.StatusCode)
	_, copyErr := io.Copy(c.Writer, resp.Body)
	if copyErr != nil {
		return nil, types.NewError(copyErr, types.ErrorCodeDoRequestFailed)
	}
	return nil, nil
}

func (a *Adaptor) GetModelList() []string {
	return nil
}

func (a *Adaptor) GetChannelName() string {
	return constant.ChannelTypeNames[constant.ChannelTypeRestAPI]
}

func (a *Adaptor) ConvertClaudeRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.ClaudeRequest) (any, error) {
	return request, nil
}

func (a *Adaptor) ConvertGeminiRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.GeminiChatRequest) (any, error) {
	return request, nil
}
/**
 * (C) Copyright IBM Corp. 2026.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

/*
 * IBM OpenAPI SDK Code Generator Version: 3.114.0-a902401e-20260427-192904
 */

// Package routingv1 : Operations and models for the RoutingV1 service
package routingv1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"time"

	"github.com/IBM/go-sdk-core/v5/core"
	common "github.com/IBM/networking-go-sdk/common"
	"github.com/go-openapi/strfmt"
)

// RoutingV1 : Routing
//
// API Version: 1.0.1
type RoutingV1 struct {
	Service *core.BaseService

	// Full url-encoded cloud resource name (CRN) of resource instance.
	Crn *string

	// Zone identifier.
	ZoneIdentifier *string
}

// DefaultServiceURL is the default URL to make service requests to.
const DefaultServiceURL = "https://api.cis.cloud.ibm.com"

// DefaultServiceName is the default key used to find external configuration information.
const DefaultServiceName = "routing"

// RoutingV1Options : Service options
type RoutingV1Options struct {
	ServiceName   string
	URL           string
	Authenticator core.Authenticator

	// Full url-encoded cloud resource name (CRN) of resource instance.
	Crn *string `validate:"required"`

	// Zone identifier.
	ZoneIdentifier *string `validate:"required"`
}

// NewRoutingV1UsingExternalConfig : constructs an instance of RoutingV1 with passed in options and external configuration.
func NewRoutingV1UsingExternalConfig(options *RoutingV1Options) (routing *RoutingV1, err error) {
	if options.ServiceName == "" {
		options.ServiceName = DefaultServiceName
	}

	if options.Authenticator == nil {
		options.Authenticator, err = core.GetAuthenticatorFromEnvironment(options.ServiceName)
		if err != nil {
			err = core.SDKErrorf(err, "", "env-auth-error", common.GetComponentInfo())
			return
		}
	}

	routing, err = NewRoutingV1(options)
	err = core.RepurposeSDKProblem(err, "new-client-error")
	if err != nil {
		return
	}

	err = routing.Service.ConfigureService(options.ServiceName)
	if err != nil {
		err = core.SDKErrorf(err, "", "client-config-error", common.GetComponentInfo())
		return
	}

	if options.URL != "" {
		err = routing.Service.SetServiceURL(options.URL)
		err = core.RepurposeSDKProblem(err, "url-set-error")
	}
	return
}

// NewRoutingV1 : constructs an instance of RoutingV1 with passed in options.
func NewRoutingV1(options *RoutingV1Options) (service *RoutingV1, err error) {
	serviceOptions := &core.ServiceOptions{
		URL:           DefaultServiceURL,
		Authenticator: options.Authenticator,
	}

	err = core.ValidateStruct(options, "options")
	if err != nil {
		err = core.SDKErrorf(err, "", "invalid-global-options", common.GetComponentInfo())
		return
	}

	baseService, err := core.NewBaseService(serviceOptions)
	if err != nil {
		err = core.SDKErrorf(err, "", "new-base-error", common.GetComponentInfo())
		return
	}

	if options.URL != "" {
		err = baseService.SetServiceURL(options.URL)
		if err != nil {
			err = core.SDKErrorf(err, "", "set-url-error", common.GetComponentInfo())
			return
		}
	}

	service = &RoutingV1{
		Service: baseService,
		Crn: options.Crn,
		ZoneIdentifier: options.ZoneIdentifier,
	}

	return
}

// GetServiceURLForRegion returns the service URL to be used for the specified region
func GetServiceURLForRegion(region string) (string, error) {
	return "", core.SDKErrorf(nil, "service does not support regional URLs", "no-regional-support", common.GetComponentInfo())
}

// Clone makes a copy of "routing" suitable for processing requests.
func (routing *RoutingV1) Clone() *RoutingV1 {
	if core.IsNil(routing) {
		return nil
	}
	clone := *routing
	clone.Service = routing.Service.Clone()
	return &clone
}

// SetServiceURL sets the service URL
func (routing *RoutingV1) SetServiceURL(url string) error {
	err := routing.Service.SetServiceURL(url)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-set-error", common.GetComponentInfo())
	}
	return err
}

// GetServiceURL returns the service URL
func (routing *RoutingV1) GetServiceURL() string {
	return routing.Service.GetServiceURL()
}

// SetDefaultHeaders sets HTTP headers to be sent in every request
func (routing *RoutingV1) SetDefaultHeaders(headers http.Header) {
	routing.Service.SetDefaultHeaders(headers)
}

// SetEnableGzipCompression sets the service's EnableGzipCompression field
func (routing *RoutingV1) SetEnableGzipCompression(enableGzip bool) {
	routing.Service.SetEnableGzipCompression(enableGzip)
}

// GetEnableGzipCompression returns the service's EnableGzipCompression field
func (routing *RoutingV1) GetEnableGzipCompression() bool {
	return routing.Service.GetEnableGzipCompression()
}

// EnableRetries enables automatic retries for requests invoked for this service instance.
// If either parameter is specified as 0, then a default value is used instead.
func (routing *RoutingV1) EnableRetries(maxRetries int, maxRetryInterval time.Duration) {
	routing.Service.EnableRetries(maxRetries, maxRetryInterval)
}

// DisableRetries disables automatic retries for requests invoked for this service instance.
func (routing *RoutingV1) DisableRetries() {
	routing.Service.DisableRetries()
}

// GetSmartRouting : Get Routing feature smart routing setting
// Get Routing feature smart routing setting for a zone.
func (routing *RoutingV1) GetSmartRouting(getSmartRoutingOptions *GetSmartRoutingOptions) (result *SmartRoutingResp, response *core.DetailedResponse, err error) {
	result, response, err = routing.GetSmartRoutingWithContext(context.Background(), getSmartRoutingOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetSmartRoutingWithContext is an alternate form of the GetSmartRouting method which supports a Context parameter
func (routing *RoutingV1) GetSmartRoutingWithContext(ctx context.Context, getSmartRoutingOptions *GetSmartRoutingOptions) (result *SmartRoutingResp, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(getSmartRoutingOptions, "getSmartRoutingOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"crn": *routing.Crn,
		"zone_identifier": *routing.ZoneIdentifier,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = routing.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(routing.Service.Options.URL, `/v1/{crn}/zones/{zone_identifier}/routing/smart_routing`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("routing", "V1", "GetSmartRouting")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getSmartRoutingOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = routing.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_smart_routing", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalSmartRoutingResp)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateSmartRouting : Update Routing feature smart route setting
// Update Routing feature smart route setting for a zone.
func (routing *RoutingV1) UpdateSmartRouting(updateSmartRoutingOptions *UpdateSmartRoutingOptions) (result *SmartRoutingResp, response *core.DetailedResponse, err error) {
	result, response, err = routing.UpdateSmartRoutingWithContext(context.Background(), updateSmartRoutingOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateSmartRoutingWithContext is an alternate form of the UpdateSmartRouting method which supports a Context parameter
func (routing *RoutingV1) UpdateSmartRoutingWithContext(ctx context.Context, updateSmartRoutingOptions *UpdateSmartRoutingOptions) (result *SmartRoutingResp, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(updateSmartRoutingOptions, "updateSmartRoutingOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"crn": *routing.Crn,
		"zone_identifier": *routing.ZoneIdentifier,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = routing.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(routing.Service.Options.URL, `/v1/{crn}/zones/{zone_identifier}/routing/smart_routing`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("routing", "V1", "UpdateSmartRouting")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateSmartRoutingOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateSmartRoutingOptions.Value != nil {
		body["value"] = updateSmartRoutingOptions.Value
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = routing.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_smart_routing", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalSmartRoutingResp)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetRoutingTieredCaching : Get routing tiered cache setting
// Get routing tiered cache setting for a zone.
func (routing *RoutingV1) GetRoutingTieredCaching(getRoutingTieredCachingOptions *GetRoutingTieredCachingOptions) (result *RoutingTieredCachingResp, response *core.DetailedResponse, err error) {
	result, response, err = routing.GetRoutingTieredCachingWithContext(context.Background(), getRoutingTieredCachingOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetRoutingTieredCachingWithContext is an alternate form of the GetRoutingTieredCaching method which supports a Context parameter
func (routing *RoutingV1) GetRoutingTieredCachingWithContext(ctx context.Context, getRoutingTieredCachingOptions *GetRoutingTieredCachingOptions) (result *RoutingTieredCachingResp, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(getRoutingTieredCachingOptions, "getRoutingTieredCachingOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"crn": *routing.Crn,
		"zone_identifier": *routing.ZoneIdentifier,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = routing.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(routing.Service.Options.URL, `/v1/{crn}/zones/{zone_identifier}/routing/tiered_caching`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("routing", "V1", "GetRoutingTieredCaching")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getRoutingTieredCachingOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = routing.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_routing_tiered_caching", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalRoutingTieredCachingResp)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateRoutingTieredCaching : Update routing tiered cache setting
// Update routing tiered cache setting for a zone.
func (routing *RoutingV1) UpdateRoutingTieredCaching(updateRoutingTieredCachingOptions *UpdateRoutingTieredCachingOptions) (result *RoutingTieredCachingResp, response *core.DetailedResponse, err error) {
	result, response, err = routing.UpdateRoutingTieredCachingWithContext(context.Background(), updateRoutingTieredCachingOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateRoutingTieredCachingWithContext is an alternate form of the UpdateRoutingTieredCaching method which supports a Context parameter
func (routing *RoutingV1) UpdateRoutingTieredCachingWithContext(ctx context.Context, updateRoutingTieredCachingOptions *UpdateRoutingTieredCachingOptions) (result *RoutingTieredCachingResp, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(updateRoutingTieredCachingOptions, "updateRoutingTieredCachingOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"crn": *routing.Crn,
		"zone_identifier": *routing.ZoneIdentifier,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = routing.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(routing.Service.Options.URL, `/v1/{crn}/zones/{zone_identifier}/routing/tiered_caching`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("routing", "V1", "UpdateRoutingTieredCaching")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateRoutingTieredCachingOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateRoutingTieredCachingOptions.Value != nil {
		body["value"] = updateRoutingTieredCachingOptions.Value
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = routing.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_routing_tiered_caching", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalRoutingTieredCachingResp)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetRoutingLatency : Get Routing Latency Analytics
// Get Routing Latency Analytics for a given zone.
func (routing *RoutingV1) GetRoutingLatency(getRoutingLatencyOptions *GetRoutingLatencyOptions) (result *RoutingLatencyResp, response *core.DetailedResponse, err error) {
	result, response, err = routing.GetRoutingLatencyWithContext(context.Background(), getRoutingLatencyOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetRoutingLatencyWithContext is an alternate form of the GetRoutingLatency method which supports a Context parameter
func (routing *RoutingV1) GetRoutingLatencyWithContext(ctx context.Context, getRoutingLatencyOptions *GetRoutingLatencyOptions) (result *RoutingLatencyResp, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(getRoutingLatencyOptions, "getRoutingLatencyOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"crn": *routing.Crn,
		"zone_identifier": *routing.ZoneIdentifier,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = routing.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(routing.Service.Options.URL, `/v1/{crn}/zones/{zone_identifier}/routing/latency`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("routing", "V1", "GetRoutingLatency")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getRoutingLatencyOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if getRoutingLatencyOptions.Bins != nil {
		builder.AddQuery("bins", fmt.Sprint(*getRoutingLatencyOptions.Bins))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = routing.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_routing_latency", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalRoutingLatencyResp)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetRoutingLatencyColos : Get Routing Latency Colos Analytics
// Get Routing Latency Colos Analytics for a given zone.
func (routing *RoutingV1) GetRoutingLatencyColos(getRoutingLatencyColosOptions *GetRoutingLatencyColosOptions) (result *RoutingLatencyColosResp, response *core.DetailedResponse, err error) {
	result, response, err = routing.GetRoutingLatencyColosWithContext(context.Background(), getRoutingLatencyColosOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetRoutingLatencyColosWithContext is an alternate form of the GetRoutingLatencyColos method which supports a Context parameter
func (routing *RoutingV1) GetRoutingLatencyColosWithContext(ctx context.Context, getRoutingLatencyColosOptions *GetRoutingLatencyColosOptions) (result *RoutingLatencyColosResp, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(getRoutingLatencyColosOptions, "getRoutingLatencyColosOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"crn": *routing.Crn,
		"zone_identifier": *routing.ZoneIdentifier,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = routing.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(routing.Service.Options.URL, `/v1/{crn}/zones/{zone_identifier}/routing/latency/colos`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("routing", "V1", "GetRoutingLatencyColos")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getRoutingLatencyColosOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = routing.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_routing_latency_colos", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalRoutingLatencyColosResp)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}
func getServiceComponentInfo() *core.ProblemComponent {
	return core.NewProblemComponent(DefaultServiceName, "1.0.1")
}

// GetRoutingLatencyColosOptions : The GetRoutingLatencyColos options.
type GetRoutingLatencyColosOptions struct {

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetRoutingLatencyColosOptions : Instantiate GetRoutingLatencyColosOptions
func (*RoutingV1) NewGetRoutingLatencyColosOptions() *GetRoutingLatencyColosOptions {
	return &GetRoutingLatencyColosOptions{}
}

// SetHeaders : Allow user to set Headers
func (options *GetRoutingLatencyColosOptions) SetHeaders(param map[string]string) *GetRoutingLatencyColosOptions {
	options.Headers = param
	return options
}

// GetRoutingLatencyOptions : The GetRoutingLatency options.
type GetRoutingLatencyOptions struct {
	// the number of bins.
	Bins *int64 `json:"bins,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetRoutingLatencyOptions : Instantiate GetRoutingLatencyOptions
func (*RoutingV1) NewGetRoutingLatencyOptions() *GetRoutingLatencyOptions {
	return &GetRoutingLatencyOptions{}
}

// SetBins : Allow user to set Bins
func (_options *GetRoutingLatencyOptions) SetBins(bins int64) *GetRoutingLatencyOptions {
	_options.Bins = core.Int64Ptr(bins)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetRoutingLatencyOptions) SetHeaders(param map[string]string) *GetRoutingLatencyOptions {
	options.Headers = param
	return options
}

// GetRoutingTieredCachingOptions : The GetRoutingTieredCaching options.
type GetRoutingTieredCachingOptions struct {

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetRoutingTieredCachingOptions : Instantiate GetRoutingTieredCachingOptions
func (*RoutingV1) NewGetRoutingTieredCachingOptions() *GetRoutingTieredCachingOptions {
	return &GetRoutingTieredCachingOptions{}
}

// SetHeaders : Allow user to set Headers
func (options *GetRoutingTieredCachingOptions) SetHeaders(param map[string]string) *GetRoutingTieredCachingOptions {
	options.Headers = param
	return options
}

// GetSmartRoutingOptions : The GetSmartRouting options.
type GetSmartRoutingOptions struct {

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetSmartRoutingOptions : Instantiate GetSmartRoutingOptions
func (*RoutingV1) NewGetSmartRoutingOptions() *GetSmartRoutingOptions {
	return &GetSmartRoutingOptions{}
}

// SetHeaders : Allow user to set Headers
func (options *GetSmartRoutingOptions) SetHeaders(param map[string]string) *GetSmartRoutingOptions {
	options.Headers = param
	return options
}

// RoutingLatencyColosRespResult : Container for response information.
type RoutingLatencyColosRespResult struct {
	// type.
	Type *string `json:"type" validate:"required"`

	// features.
	Features []RoutingLatencyColosRespResultFeaturesItem `json:"features" validate:"required"`
}

// UnmarshalRoutingLatencyColosRespResult unmarshals an instance of RoutingLatencyColosRespResult from the specified map of raw messages.
func UnmarshalRoutingLatencyColosRespResult(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingLatencyColosRespResult)
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "features", &obj.Features, UnmarshalRoutingLatencyColosRespResultFeaturesItem)
	if err != nil {
		err = core.SDKErrorf(err, "", "features-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RoutingLatencyColosRespResultFeaturesItem : RoutingLatencyColosRespResultFeaturesItem struct
type RoutingLatencyColosRespResultFeaturesItem struct {
	// code.
	Code *string `json:"code,omitempty"`

	// routing request count.
	SmartRoutingReqCount *int64 `json:"smart_routing_req_count,omitempty"`

	// pct avg change.
	PctAvgChange *float64 `json:"pct_avg_change,omitempty"`

	// no smart routing avg.
	NoSmartRoutingAvg *float64 `json:"no_smart_routing_avg,omitempty"`

	// no smart routing avg.
	SmartRoutingAvg *float64 `json:"smart_routing_avg,omitempty"`

	// geometry.
	Geometry *RoutingLatencyColosRespResultFeaturesItemGeometry `json:"geometry,omitempty"`
}

// UnmarshalRoutingLatencyColosRespResultFeaturesItem unmarshals an instance of RoutingLatencyColosRespResultFeaturesItem from the specified map of raw messages.
func UnmarshalRoutingLatencyColosRespResultFeaturesItem(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingLatencyColosRespResultFeaturesItem)
	err = core.UnmarshalPrimitive(m, "code", &obj.Code)
	if err != nil {
		err = core.SDKErrorf(err, "", "code-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "smart_routing_req_count", &obj.SmartRoutingReqCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "smart_routing_req_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "pct_avg_change", &obj.PctAvgChange)
	if err != nil {
		err = core.SDKErrorf(err, "", "pct_avg_change-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "no_smart_routing_avg", &obj.NoSmartRoutingAvg)
	if err != nil {
		err = core.SDKErrorf(err, "", "no_smart_routing_avg-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "smart_routing_avg", &obj.SmartRoutingAvg)
	if err != nil {
		err = core.SDKErrorf(err, "", "smart_routing_avg-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "geometry", &obj.Geometry, UnmarshalRoutingLatencyColosRespResultFeaturesItemGeometry)
	if err != nil {
		err = core.SDKErrorf(err, "", "geometry-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RoutingLatencyColosRespResultFeaturesItemGeometry : geometry.
type RoutingLatencyColosRespResultFeaturesItemGeometry struct {
	// coordinates.
	Coordinates []float32 `json:"coordinates,omitempty"`

	// type.
	Type *string `json:"type,omitempty"`
}

// UnmarshalRoutingLatencyColosRespResultFeaturesItemGeometry unmarshals an instance of RoutingLatencyColosRespResultFeaturesItemGeometry from the specified map of raw messages.
func UnmarshalRoutingLatencyColosRespResultFeaturesItemGeometry(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingLatencyColosRespResultFeaturesItemGeometry)
	err = core.UnmarshalPrimitive(m, "coordinates", &obj.Coordinates)
	if err != nil {
		err = core.SDKErrorf(err, "", "coordinates-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RoutingLatencyRespResult : Container for response information.
type RoutingLatencyRespResult struct {
	// percent smart routed.
	PercentSmartRouted *float32 `json:"percent_smart_routed" validate:"required"`

	// the number of bin.
	Bins *int64 `json:"bins" validate:"required"`

	// range.
	Range *RoutingLatencyRespResultRange `json:"range" validate:"required"`

	// time range.
	TimeRange *RoutingLatencyRespResultTimeRange `json:"time_range" validate:"required"`

	// date.
	Data *RoutingLatencyRespResultData `json:"data" validate:"required"`
}

// UnmarshalRoutingLatencyRespResult unmarshals an instance of RoutingLatencyRespResult from the specified map of raw messages.
func UnmarshalRoutingLatencyRespResult(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingLatencyRespResult)
	err = core.UnmarshalPrimitive(m, "percent_smart_routed", &obj.PercentSmartRouted)
	if err != nil {
		err = core.SDKErrorf(err, "", "percent_smart_routed-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "bins", &obj.Bins)
	if err != nil {
		err = core.SDKErrorf(err, "", "bins-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "range", &obj.Range, UnmarshalRoutingLatencyRespResultRange)
	if err != nil {
		err = core.SDKErrorf(err, "", "range-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "time_range", &obj.TimeRange, UnmarshalRoutingLatencyRespResultTimeRange)
	if err != nil {
		err = core.SDKErrorf(err, "", "time_range-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "data", &obj.Data, UnmarshalRoutingLatencyRespResultData)
	if err != nil {
		err = core.SDKErrorf(err, "", "data-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RoutingLatencyRespResultData : date.
type RoutingLatencyRespResultData struct {
	// lable.
	Lable []string `json:"lable,omitempty"`

	// counts.
	Counts []int64 `json:"counts,omitempty"`

	// averages.
	Averages []int64 `json:"averages,omitempty"`
}

// UnmarshalRoutingLatencyRespResultData unmarshals an instance of RoutingLatencyRespResultData from the specified map of raw messages.
func UnmarshalRoutingLatencyRespResultData(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingLatencyRespResultData)
	err = core.UnmarshalPrimitive(m, "lable", &obj.Lable)
	if err != nil {
		err = core.SDKErrorf(err, "", "lable-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "counts", &obj.Counts)
	if err != nil {
		err = core.SDKErrorf(err, "", "counts-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "averages", &obj.Averages)
	if err != nil {
		err = core.SDKErrorf(err, "", "averages-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RoutingLatencyRespResultRange : range.
type RoutingLatencyRespResultRange struct {
	// min time.
	Min *int64 `json:"min,omitempty"`

	// max time.
	Max *int64 `json:"max,omitempty"`
}

// UnmarshalRoutingLatencyRespResultRange unmarshals an instance of RoutingLatencyRespResultRange from the specified map of raw messages.
func UnmarshalRoutingLatencyRespResultRange(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingLatencyRespResultRange)
	err = core.UnmarshalPrimitive(m, "min", &obj.Min)
	if err != nil {
		err = core.SDKErrorf(err, "", "min-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "max", &obj.Max)
	if err != nil {
		err = core.SDKErrorf(err, "", "max-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RoutingLatencyRespResultTimeRange : time range.
type RoutingLatencyRespResultTimeRange struct {
	// min time.
	Min *strfmt.DateTime `json:"min,omitempty"`

	// max time.
	Max *strfmt.DateTime `json:"max,omitempty"`
}

// UnmarshalRoutingLatencyRespResultTimeRange unmarshals an instance of RoutingLatencyRespResultTimeRange from the specified map of raw messages.
func UnmarshalRoutingLatencyRespResultTimeRange(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingLatencyRespResultTimeRange)
	err = core.UnmarshalPrimitive(m, "min", &obj.Min)
	if err != nil {
		err = core.SDKErrorf(err, "", "min-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "max", &obj.Max)
	if err != nil {
		err = core.SDKErrorf(err, "", "max-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RoutingTieredCachingRespResult : Container for response information.
type RoutingTieredCachingRespResult struct {
	// ID.
	ID *string `json:"id" validate:"required"`

	// Value.
	Value *string `json:"value" validate:"required"`

	// Editable.
	Editable *bool `json:"editable" validate:"required"`

	// Modified date.
	ModifiedOn *strfmt.DateTime `json:"modified_on" validate:"required"`
}

// UnmarshalRoutingTieredCachingRespResult unmarshals an instance of RoutingTieredCachingRespResult from the specified map of raw messages.
func UnmarshalRoutingTieredCachingRespResult(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingTieredCachingRespResult)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "value", &obj.Value)
	if err != nil {
		err = core.SDKErrorf(err, "", "value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "editable", &obj.Editable)
	if err != nil {
		err = core.SDKErrorf(err, "", "editable-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "modified_on", &obj.ModifiedOn)
	if err != nil {
		err = core.SDKErrorf(err, "", "modified_on-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// SmartRoutingRespResult : Container for response information.
type SmartRoutingRespResult struct {
	// ID.
	ID *string `json:"id" validate:"required"`

	// Value.
	Value *string `json:"value" validate:"required"`

	// Editable.
	Editable *bool `json:"editable" validate:"required"`

	// Modified date.
	ModifiedOn *strfmt.DateTime `json:"modified_on" validate:"required"`
}

// UnmarshalSmartRoutingRespResult unmarshals an instance of SmartRoutingRespResult from the specified map of raw messages.
func UnmarshalSmartRoutingRespResult(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(SmartRoutingRespResult)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "value", &obj.Value)
	if err != nil {
		err = core.SDKErrorf(err, "", "value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "editable", &obj.Editable)
	if err != nil {
		err = core.SDKErrorf(err, "", "editable-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "modified_on", &obj.ModifiedOn)
	if err != nil {
		err = core.SDKErrorf(err, "", "modified_on-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// UpdateRoutingTieredCachingOptions : The UpdateRoutingTieredCaching options.
type UpdateRoutingTieredCachingOptions struct {
	// Value.
	Value *string `json:"value,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the UpdateRoutingTieredCachingOptions.Value property.
// Value.
const (
	UpdateRoutingTieredCachingOptions_Value_Off = "off"
	UpdateRoutingTieredCachingOptions_Value_On = "on"
)

// NewUpdateRoutingTieredCachingOptions : Instantiate UpdateRoutingTieredCachingOptions
func (*RoutingV1) NewUpdateRoutingTieredCachingOptions() *UpdateRoutingTieredCachingOptions {
	return &UpdateRoutingTieredCachingOptions{}
}

// SetValue : Allow user to set Value
func (_options *UpdateRoutingTieredCachingOptions) SetValue(value string) *UpdateRoutingTieredCachingOptions {
	_options.Value = core.StringPtr(value)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateRoutingTieredCachingOptions) SetHeaders(param map[string]string) *UpdateRoutingTieredCachingOptions {
	options.Headers = param
	return options
}

// UpdateSmartRoutingOptions : The UpdateSmartRouting options.
type UpdateSmartRoutingOptions struct {
	// Value.
	Value *string `json:"value,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the UpdateSmartRoutingOptions.Value property.
// Value.
const (
	UpdateSmartRoutingOptions_Value_Off = "off"
	UpdateSmartRoutingOptions_Value_On = "on"
)

// NewUpdateSmartRoutingOptions : Instantiate UpdateSmartRoutingOptions
func (*RoutingV1) NewUpdateSmartRoutingOptions() *UpdateSmartRoutingOptions {
	return &UpdateSmartRoutingOptions{}
}

// SetValue : Allow user to set Value
func (_options *UpdateSmartRoutingOptions) SetValue(value string) *UpdateSmartRoutingOptions {
	_options.Value = core.StringPtr(value)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateSmartRoutingOptions) SetHeaders(param map[string]string) *UpdateSmartRoutingOptions {
	options.Headers = param
	return options
}

// RoutingLatencyColosResp : routing latency colos response.
type RoutingLatencyColosResp struct {
	// Container for response information.
	Result *RoutingLatencyColosRespResult `json:"result" validate:"required"`

	// Was the get successful.
	Success *bool `json:"success" validate:"required"`

	// Array of errors encountered.
	Errors [][]string `json:"errors" validate:"required"`

	// Array of messages returned.
	Messages [][]string `json:"messages" validate:"required"`
}

// UnmarshalRoutingLatencyColosResp unmarshals an instance of RoutingLatencyColosResp from the specified map of raw messages.
func UnmarshalRoutingLatencyColosResp(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingLatencyColosResp)
	err = core.UnmarshalModel(m, "result", &obj.Result, UnmarshalRoutingLatencyColosRespResult)
	if err != nil {
		err = core.SDKErrorf(err, "", "result-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "success", &obj.Success)
	if err != nil {
		err = core.SDKErrorf(err, "", "success-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "errors", &obj.Errors)
	if err != nil {
		err = core.SDKErrorf(err, "", "errors-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "messages", &obj.Messages)
	if err != nil {
		err = core.SDKErrorf(err, "", "messages-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RoutingLatencyResp : routing latency response.
type RoutingLatencyResp struct {
	// Container for response information.
	Result *RoutingLatencyRespResult `json:"result" validate:"required"`

	// Was the get successful.
	Success *bool `json:"success" validate:"required"`

	// Array of errors encountered.
	Errors [][]string `json:"errors" validate:"required"`

	// Array of messages returned.
	Messages [][]string `json:"messages" validate:"required"`
}

// UnmarshalRoutingLatencyResp unmarshals an instance of RoutingLatencyResp from the specified map of raw messages.
func UnmarshalRoutingLatencyResp(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingLatencyResp)
	err = core.UnmarshalModel(m, "result", &obj.Result, UnmarshalRoutingLatencyRespResult)
	if err != nil {
		err = core.SDKErrorf(err, "", "result-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "success", &obj.Success)
	if err != nil {
		err = core.SDKErrorf(err, "", "success-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "errors", &obj.Errors)
	if err != nil {
		err = core.SDKErrorf(err, "", "errors-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "messages", &obj.Messages)
	if err != nil {
		err = core.SDKErrorf(err, "", "messages-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RoutingTieredCachingResp : tiered routing cache response.
type RoutingTieredCachingResp struct {
	// Container for response information.
	Result *RoutingTieredCachingRespResult `json:"result" validate:"required"`

	// Was the get successful.
	Success *bool `json:"success" validate:"required"`

	// Array of errors encountered.
	Errors [][]string `json:"errors" validate:"required"`

	// Array of messages returned.
	Messages [][]string `json:"messages" validate:"required"`
}

// UnmarshalRoutingTieredCachingResp unmarshals an instance of RoutingTieredCachingResp from the specified map of raw messages.
func UnmarshalRoutingTieredCachingResp(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RoutingTieredCachingResp)
	err = core.UnmarshalModel(m, "result", &obj.Result, UnmarshalRoutingTieredCachingRespResult)
	if err != nil {
		err = core.SDKErrorf(err, "", "result-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "success", &obj.Success)
	if err != nil {
		err = core.SDKErrorf(err, "", "success-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "errors", &obj.Errors)
	if err != nil {
		err = core.SDKErrorf(err, "", "errors-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "messages", &obj.Messages)
	if err != nil {
		err = core.SDKErrorf(err, "", "messages-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// SmartRoutingResp : smart routing response.
type SmartRoutingResp struct {
	// Container for response information.
	Result *SmartRoutingRespResult `json:"result" validate:"required"`

	// Was the get successful.
	Success *bool `json:"success" validate:"required"`

	// Array of errors encountered.
	Errors [][]string `json:"errors" validate:"required"`

	// Array of messages returned.
	Messages [][]string `json:"messages" validate:"required"`
}

// UnmarshalSmartRoutingResp unmarshals an instance of SmartRoutingResp from the specified map of raw messages.
func UnmarshalSmartRoutingResp(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(SmartRoutingResp)
	err = core.UnmarshalModel(m, "result", &obj.Result, UnmarshalSmartRoutingRespResult)
	if err != nil {
		err = core.SDKErrorf(err, "", "result-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "success", &obj.Success)
	if err != nil {
		err = core.SDKErrorf(err, "", "success-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "errors", &obj.Errors)
	if err != nil {
		err = core.SDKErrorf(err, "", "errors-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "messages", &obj.Messages)
	if err != nil {
		err = core.SDKErrorf(err, "", "messages-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

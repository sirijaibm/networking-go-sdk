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

// Package healthcheckvsiv1 : Operations and models for the HealthcheckVsiV1 service
package healthcheckvsiv1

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

// HealthcheckVsiV1 : GLB Health Event API for Healthcheck VSI
//
// API Version: 1.0.0
type HealthcheckVsiV1 struct {
	Service *core.BaseService
}

// DefaultServiceURL is the default URL to make service requests to.
const DefaultServiceURL = "https://admin.dns-svcs.cloud.ibm.com/internal/v1"

// DefaultServiceName is the default key used to find external configuration information.
const DefaultServiceName = "healthcheck_vsi"

// HealthcheckVsiV1Options : Service options
type HealthcheckVsiV1Options struct {
	ServiceName   string
	URL           string
	Authenticator core.Authenticator
}

// NewHealthcheckVsiV1UsingExternalConfig : constructs an instance of HealthcheckVsiV1 with passed in options and external configuration.
func NewHealthcheckVsiV1UsingExternalConfig(options *HealthcheckVsiV1Options) (healthcheckVsi *HealthcheckVsiV1, err error) {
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

	healthcheckVsi, err = NewHealthcheckVsiV1(options)
	err = core.RepurposeSDKProblem(err, "new-client-error")
	if err != nil {
		return
	}

	err = healthcheckVsi.Service.ConfigureService(options.ServiceName)
	if err != nil {
		err = core.SDKErrorf(err, "", "client-config-error", common.GetComponentInfo())
		return
	}

	if options.URL != "" {
		err = healthcheckVsi.Service.SetServiceURL(options.URL)
		err = core.RepurposeSDKProblem(err, "url-set-error")
	}
	return
}

// NewHealthcheckVsiV1 : constructs an instance of HealthcheckVsiV1 with passed in options.
func NewHealthcheckVsiV1(options *HealthcheckVsiV1Options) (service *HealthcheckVsiV1, err error) {
	serviceOptions := &core.ServiceOptions{
		URL:           DefaultServiceURL,
		Authenticator: options.Authenticator,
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

	service = &HealthcheckVsiV1{
		Service: baseService,
	}

	return
}

// GetServiceURLForRegion returns the service URL to be used for the specified region
func GetServiceURLForRegion(region string) (string, error) {
	return "", core.SDKErrorf(nil, "service does not support regional URLs", "no-regional-support", common.GetComponentInfo())
}

// Clone makes a copy of "healthcheckVsi" suitable for processing requests.
func (healthcheckVsi *HealthcheckVsiV1) Clone() *HealthcheckVsiV1 {
	if core.IsNil(healthcheckVsi) {
		return nil
	}
	clone := *healthcheckVsi
	clone.Service = healthcheckVsi.Service.Clone()
	return &clone
}

// SetServiceURL sets the service URL
func (healthcheckVsi *HealthcheckVsiV1) SetServiceURL(url string) error {
	err := healthcheckVsi.Service.SetServiceURL(url)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-set-error", common.GetComponentInfo())
	}
	return err
}

// GetServiceURL returns the service URL
func (healthcheckVsi *HealthcheckVsiV1) GetServiceURL() string {
	return healthcheckVsi.Service.GetServiceURL()
}

// SetDefaultHeaders sets HTTP headers to be sent in every request
func (healthcheckVsi *HealthcheckVsiV1) SetDefaultHeaders(headers http.Header) {
	healthcheckVsi.Service.SetDefaultHeaders(headers)
}

// SetEnableGzipCompression sets the service's EnableGzipCompression field
func (healthcheckVsi *HealthcheckVsiV1) SetEnableGzipCompression(enableGzip bool) {
	healthcheckVsi.Service.SetEnableGzipCompression(enableGzip)
}

// GetEnableGzipCompression returns the service's EnableGzipCompression field
func (healthcheckVsi *HealthcheckVsiV1) GetEnableGzipCompression() bool {
	return healthcheckVsi.Service.GetEnableGzipCompression()
}

// EnableRetries enables automatic retries for requests invoked for this service instance.
// If either parameter is specified as 0, then a default value is used instead.
func (healthcheckVsi *HealthcheckVsiV1) EnableRetries(maxRetries int, maxRetryInterval time.Duration) {
	healthcheckVsi.Service.EnableRetries(maxRetries, maxRetryInterval)
}

// DisableRetries disables automatic retries for requests invoked for this service instance.
func (healthcheckVsi *HealthcheckVsiV1) DisableRetries() {
	healthcheckVsi.Service.DisableRetries()
}

// EditHealtcheckVsi : Edit Healthcheck VSI
// Edit healthcheck VSI document in cloudant.
func (healthcheckVsi *HealthcheckVsiV1) EditHealtcheckVsi(editHealtcheckVsiOptions *EditHealtcheckVsiOptions) (result *HealthcheckVsi, response *core.DetailedResponse, err error) {
	result, response, err = healthcheckVsi.EditHealtcheckVsiWithContext(context.Background(), editHealtcheckVsiOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// EditHealtcheckVsiWithContext is an alternate form of the EditHealtcheckVsi method which supports a Context parameter
func (healthcheckVsi *HealthcheckVsiV1) EditHealtcheckVsiWithContext(ctx context.Context, editHealtcheckVsiOptions *EditHealtcheckVsiOptions) (result *HealthcheckVsi, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(editHealtcheckVsiOptions, "editHealtcheckVsiOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(editHealtcheckVsiOptions, "editHealtcheckVsiOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"vsi_doc_id": *editHealtcheckVsiOptions.VsiDocID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = healthcheckVsi.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(healthcheckVsi.Service.Options.URL, `/healthcheck/vsi/{vsi_doc_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("healthcheck_vsi", "V1", "EditHealtcheckVsi")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range editHealtcheckVsiOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")
	if editHealtcheckVsiOptions.XCorrelationID != nil {
		builder.AddHeader("X-Correlation-ID", fmt.Sprint(*editHealtcheckVsiOptions.XCorrelationID))
	}

	body := make(map[string]interface{})
	if editHealtcheckVsiOptions.VsiID != nil {
		body["vsi_id"] = editHealtcheckVsiOptions.VsiID
	}
	if editHealtcheckVsiOptions.State != nil {
		body["state"] = editHealtcheckVsiOptions.State
	}
	if editHealtcheckVsiOptions.ManagementAddress != nil {
		body["management_address"] = editHealtcheckVsiOptions.ManagementAddress
	}
	if editHealtcheckVsiOptions.ManagementSubnet != nil {
		body["management_subnet"] = editHealtcheckVsiOptions.ManagementSubnet
	}
	if editHealtcheckVsiOptions.Name != nil {
		body["name"] = editHealtcheckVsiOptions.Name
	}
	if editHealtcheckVsiOptions.LoginCredentials != nil {
		body["login_credentials"] = editHealtcheckVsiOptions.LoginCredentials
	}
	if editHealtcheckVsiOptions.Region != nil {
		body["region"] = editHealtcheckVsiOptions.Region
	}
	if editHealtcheckVsiOptions.Az != nil {
		body["az"] = editHealtcheckVsiOptions.Az
	}
	if editHealtcheckVsiOptions.CustomerNetworks != nil {
		body["customer_networks"] = editHealtcheckVsiOptions.CustomerNetworks
	}
	if editHealtcheckVsiOptions.PerformanceProfile != nil {
		body["performance_profile"] = editHealtcheckVsiOptions.PerformanceProfile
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
	response, err = healthcheckVsi.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "edit_healtcheck_vsi", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalHealthcheckVsi)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateOriginStatus : Update healthcheck status of an origin
// Update healthcheck status of an origin.
func (healthcheckVsi *HealthcheckVsiV1) UpdateOriginStatus(updateOriginStatusOptions *UpdateOriginStatusOptions) (result *HealthcheckOrigin, response *core.DetailedResponse, err error) {
	result, response, err = healthcheckVsi.UpdateOriginStatusWithContext(context.Background(), updateOriginStatusOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateOriginStatusWithContext is an alternate form of the UpdateOriginStatus method which supports a Context parameter
func (healthcheckVsi *HealthcheckVsiV1) UpdateOriginStatusWithContext(ctx context.Context, updateOriginStatusOptions *UpdateOriginStatusOptions) (result *HealthcheckOrigin, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateOriginStatusOptions, "updateOriginStatusOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateOriginStatusOptions, "updateOriginStatusOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"vsi_doc_id": *updateOriginStatusOptions.VsiDocID,
		"origin_doc_id": *updateOriginStatusOptions.OriginDocID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = healthcheckVsi.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(healthcheckVsi.Service.Options.URL, `/healthcheck/vsi/{vsi_doc_id}/origins/{origin_doc_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("healthcheck_vsi", "V1", "UpdateOriginStatus")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateOriginStatusOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")
	if updateOriginStatusOptions.XCorrelationID != nil {
		builder.AddHeader("X-Correlation-ID", fmt.Sprint(*updateOriginStatusOptions.XCorrelationID))
	}

	body := make(map[string]interface{})
	if updateOriginStatusOptions.Status != nil {
		body["status"] = updateOriginStatusOptions.Status
	}
	if updateOriginStatusOptions.HealthFailureReason != nil {
		body["health_failure_reason"] = updateOriginStatusOptions.HealthFailureReason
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
	response, err = healthcheckVsi.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_origin_status", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalHealthcheckOrigin)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateAppStatus : Update status of an application
// Update status of an application.
func (healthcheckVsi *HealthcheckVsiV1) UpdateAppStatus(updateAppStatusOptions *UpdateAppStatusOptions) (result *AppStatus, response *core.DetailedResponse, err error) {
	result, response, err = healthcheckVsi.UpdateAppStatusWithContext(context.Background(), updateAppStatusOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateAppStatusWithContext is an alternate form of the UpdateAppStatus method which supports a Context parameter
func (healthcheckVsi *HealthcheckVsiV1) UpdateAppStatusWithContext(ctx context.Context, updateAppStatusOptions *UpdateAppStatusOptions) (result *AppStatus, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateAppStatusOptions, "updateAppStatusOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateAppStatusOptions, "updateAppStatusOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"vsi_doc_id": *updateAppStatusOptions.VsiDocID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = healthcheckVsi.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(healthcheckVsi.Service.Options.URL, `/healthcheck/vsi/{vsi_doc_id}/application`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("healthcheck_vsi", "V1", "UpdateAppStatus")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateAppStatusOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")
	if updateAppStatusOptions.XCorrelationID != nil {
		builder.AddHeader("X-Correlation-ID", fmt.Sprint(*updateAppStatusOptions.XCorrelationID))
	}

	body := make(map[string]interface{})
	if updateAppStatusOptions.Application != nil {
		body["application"] = updateAppStatusOptions.Application
	}
	if updateAppStatusOptions.Health != nil {
		body["health"] = updateAppStatusOptions.Health
	}
	if updateAppStatusOptions.SubnetCrn != nil {
		body["subnet_crn"] = updateAppStatusOptions.SubnetCrn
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
	response, err = healthcheckVsi.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_app_status", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalAppStatus)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}
func getServiceComponentInfo() *core.ProblemComponent {
	return core.NewProblemComponent(DefaultServiceName, "1.0.0")
}

// EditHealtcheckVsiOptions : The EditHealtcheckVsi options.
type EditHealtcheckVsiOptions struct {
	// The healthcheck VSI document ID.
	VsiDocID *string `json:"vsi_doc_id" validate:"required,ne="`

	// RIAS VSI instance ID.
	VsiID *string `json:"vsi_id,omitempty"`

	// State of the Healthcheck VSI.
	State *string `json:"state,omitempty"`

	// Management address of the healthcheck VSI.
	ManagementAddress *string `json:"management_address,omitempty"`

	// RIAS subnet ID for the management address.
	ManagementSubnet *string `json:"management_subnet,omitempty"`

	// RIAS VSI name.
	Name *string `json:"name,omitempty"`

	// Login credential.
	LoginCredentials *string `json:"login_credentials,omitempty"`

	// VPC region.
	Region *string `json:"region,omitempty"`

	// VPC availability zone.
	Az *string `json:"az,omitempty"`

	// List of customer networks attached to the Healthcheck VSI.
	CustomerNetworks []CustomNetwork `json:"customer_networks,omitempty"`

	// The performance profile name of VSI.
	PerformanceProfile *string `json:"performance_profile,omitempty"`

	// Uniquely identifying a request.
	XCorrelationID *string `json:"X-Correlation-ID,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the EditHealtcheckVsiOptions.State property.
// State of the Healthcheck VSI.
const (
	EditHealtcheckVsiOptions_State_Deleted = "DELETED"
	EditHealtcheckVsiOptions_State_Deprovisioning = "DEPROVISIONING"
	EditHealtcheckVsiOptions_State_Down = "DOWN"
	EditHealtcheckVsiOptions_State_Init = "INIT"
	EditHealtcheckVsiOptions_State_Provisioning = "PROVISIONING"
	EditHealtcheckVsiOptions_State_Up = "UP"
)

// Constants associated with the EditHealtcheckVsiOptions.PerformanceProfile property.
// The performance profile name of VSI.
const (
	EditHealtcheckVsiOptions_PerformanceProfile_Bx216x64 = "bx2-16x64"
	EditHealtcheckVsiOptions_PerformanceProfile_Bx22x8 = "bx2-2x8"
	EditHealtcheckVsiOptions_PerformanceProfile_Bx28x32 = "bx2-8x32"
)

// NewEditHealtcheckVsiOptions : Instantiate EditHealtcheckVsiOptions
func (*HealthcheckVsiV1) NewEditHealtcheckVsiOptions(vsiDocID string) *EditHealtcheckVsiOptions {
	return &EditHealtcheckVsiOptions{
		VsiDocID: core.StringPtr(vsiDocID),
	}
}

// SetVsiDocID : Allow user to set VsiDocID
func (_options *EditHealtcheckVsiOptions) SetVsiDocID(vsiDocID string) *EditHealtcheckVsiOptions {
	_options.VsiDocID = core.StringPtr(vsiDocID)
	return _options
}

// SetVsiID : Allow user to set VsiID
func (_options *EditHealtcheckVsiOptions) SetVsiID(vsiID string) *EditHealtcheckVsiOptions {
	_options.VsiID = core.StringPtr(vsiID)
	return _options
}

// SetState : Allow user to set State
func (_options *EditHealtcheckVsiOptions) SetState(state string) *EditHealtcheckVsiOptions {
	_options.State = core.StringPtr(state)
	return _options
}

// SetManagementAddress : Allow user to set ManagementAddress
func (_options *EditHealtcheckVsiOptions) SetManagementAddress(managementAddress string) *EditHealtcheckVsiOptions {
	_options.ManagementAddress = core.StringPtr(managementAddress)
	return _options
}

// SetManagementSubnet : Allow user to set ManagementSubnet
func (_options *EditHealtcheckVsiOptions) SetManagementSubnet(managementSubnet string) *EditHealtcheckVsiOptions {
	_options.ManagementSubnet = core.StringPtr(managementSubnet)
	return _options
}

// SetName : Allow user to set Name
func (_options *EditHealtcheckVsiOptions) SetName(name string) *EditHealtcheckVsiOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetLoginCredentials : Allow user to set LoginCredentials
func (_options *EditHealtcheckVsiOptions) SetLoginCredentials(loginCredentials string) *EditHealtcheckVsiOptions {
	_options.LoginCredentials = core.StringPtr(loginCredentials)
	return _options
}

// SetRegion : Allow user to set Region
func (_options *EditHealtcheckVsiOptions) SetRegion(region string) *EditHealtcheckVsiOptions {
	_options.Region = core.StringPtr(region)
	return _options
}

// SetAz : Allow user to set Az
func (_options *EditHealtcheckVsiOptions) SetAz(az string) *EditHealtcheckVsiOptions {
	_options.Az = core.StringPtr(az)
	return _options
}

// SetCustomerNetworks : Allow user to set CustomerNetworks
func (_options *EditHealtcheckVsiOptions) SetCustomerNetworks(customerNetworks []CustomNetwork) *EditHealtcheckVsiOptions {
	_options.CustomerNetworks = customerNetworks
	return _options
}

// SetPerformanceProfile : Allow user to set PerformanceProfile
func (_options *EditHealtcheckVsiOptions) SetPerformanceProfile(performanceProfile string) *EditHealtcheckVsiOptions {
	_options.PerformanceProfile = core.StringPtr(performanceProfile)
	return _options
}

// SetXCorrelationID : Allow user to set XCorrelationID
func (_options *EditHealtcheckVsiOptions) SetXCorrelationID(xCorrelationID string) *EditHealtcheckVsiOptions {
	_options.XCorrelationID = core.StringPtr(xCorrelationID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *EditHealtcheckVsiOptions) SetHeaders(param map[string]string) *EditHealtcheckVsiOptions {
	options.Headers = param
	return options
}

// UpdateAppStatusOptions : The UpdateAppStatus options.
type UpdateAppStatusOptions struct {
	// The healthcheck VSI document ID.
	VsiDocID *string `json:"vsi_doc_id" validate:"required,ne="`

	// The type of the application.
	Application *string `json:"application,omitempty"`

	// Whether the application is healthy.
	Health *bool `json:"health,omitempty"`

	// The customer subnet CRN of the VSI that the application resides in.
	SubnetCrn *string `json:"subnet_crn,omitempty"`

	// Uniquely identifying a request.
	XCorrelationID *string `json:"X-Correlation-ID,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the UpdateAppStatusOptions.Application property.
// The type of the application.
const (
	UpdateAppStatusOptions_Application_CustomResolver = "custom-resolver"
)

// NewUpdateAppStatusOptions : Instantiate UpdateAppStatusOptions
func (*HealthcheckVsiV1) NewUpdateAppStatusOptions(vsiDocID string) *UpdateAppStatusOptions {
	return &UpdateAppStatusOptions{
		VsiDocID: core.StringPtr(vsiDocID),
	}
}

// SetVsiDocID : Allow user to set VsiDocID
func (_options *UpdateAppStatusOptions) SetVsiDocID(vsiDocID string) *UpdateAppStatusOptions {
	_options.VsiDocID = core.StringPtr(vsiDocID)
	return _options
}

// SetApplication : Allow user to set Application
func (_options *UpdateAppStatusOptions) SetApplication(application string) *UpdateAppStatusOptions {
	_options.Application = core.StringPtr(application)
	return _options
}

// SetHealth : Allow user to set Health
func (_options *UpdateAppStatusOptions) SetHealth(health bool) *UpdateAppStatusOptions {
	_options.Health = core.BoolPtr(health)
	return _options
}

// SetSubnetCrn : Allow user to set SubnetCrn
func (_options *UpdateAppStatusOptions) SetSubnetCrn(subnetCrn string) *UpdateAppStatusOptions {
	_options.SubnetCrn = core.StringPtr(subnetCrn)
	return _options
}

// SetXCorrelationID : Allow user to set XCorrelationID
func (_options *UpdateAppStatusOptions) SetXCorrelationID(xCorrelationID string) *UpdateAppStatusOptions {
	_options.XCorrelationID = core.StringPtr(xCorrelationID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateAppStatusOptions) SetHeaders(param map[string]string) *UpdateAppStatusOptions {
	options.Headers = param
	return options
}

// UpdateOriginStatusOptions : The UpdateOriginStatus options.
type UpdateOriginStatusOptions struct {
	// The healthcheck VSI document ID.
	VsiDocID *string `json:"vsi_doc_id" validate:"required,ne="`

	// Origin document ID.
	OriginDocID *string `json:"origin_doc_id" validate:"required,ne="`

	// healthcheck status.
	Status *string `json:"status,omitempty"`

	// healthcheck failure reason code (TODO - may add other codes in future), 'SUCCESS' is the only reason code applicable
	// to status 'UP'.
	HealthFailureReason *string `json:"health_failure_reason,omitempty"`

	// Uniquely identifying a request.
	XCorrelationID *string `json:"X-Correlation-ID,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the UpdateOriginStatusOptions.Status property.
// healthcheck status.
const (
	UpdateOriginStatusOptions_Status_Down = "DOWN"
	UpdateOriginStatusOptions_Status_Up = "UP"
)

// Constants associated with the UpdateOriginStatusOptions.HealthFailureReason property.
// healthcheck failure reason code (TODO - may add other codes in future), 'SUCCESS' is the only reason code applicable
// to status 'UP'.
const (
	UpdateOriginStatusOptions_HealthFailureReason_HttpRedirectionFailure = "HTTP_REDIRECTION_FAILURE"
	UpdateOriginStatusOptions_HealthFailureReason_HttpRequestTimeout = "HTTP_REQUEST_TIMEOUT"
	UpdateOriginStatusOptions_HealthFailureReason_HttpResponseBodyUnexpected = "HTTP_RESPONSE_BODY_UNEXPECTED"
	UpdateOriginStatusOptions_HealthFailureReason_HttpResponseCodeMismatch = "HTTP_RESPONSE_CODE_MISMATCH"
	UpdateOriginStatusOptions_HealthFailureReason_HttpsInsecureSsl = "HTTPS_INSECURE_SSL"
	UpdateOriginStatusOptions_HealthFailureReason_L3Unreachable = "L3_UNREACHABLE"
	UpdateOriginStatusOptions_HealthFailureReason_Success = "SUCCESS"
	UpdateOriginStatusOptions_HealthFailureReason_TcpConnectionReset = "TCP_CONNECTION_RESET"
	UpdateOriginStatusOptions_HealthFailureReason_TcpConnectionTimeout = "TCP_CONNECTION_TIMEOUT"
)

// NewUpdateOriginStatusOptions : Instantiate UpdateOriginStatusOptions
func (*HealthcheckVsiV1) NewUpdateOriginStatusOptions(vsiDocID string, originDocID string) *UpdateOriginStatusOptions {
	return &UpdateOriginStatusOptions{
		VsiDocID: core.StringPtr(vsiDocID),
		OriginDocID: core.StringPtr(originDocID),
	}
}

// SetVsiDocID : Allow user to set VsiDocID
func (_options *UpdateOriginStatusOptions) SetVsiDocID(vsiDocID string) *UpdateOriginStatusOptions {
	_options.VsiDocID = core.StringPtr(vsiDocID)
	return _options
}

// SetOriginDocID : Allow user to set OriginDocID
func (_options *UpdateOriginStatusOptions) SetOriginDocID(originDocID string) *UpdateOriginStatusOptions {
	_options.OriginDocID = core.StringPtr(originDocID)
	return _options
}

// SetStatus : Allow user to set Status
func (_options *UpdateOriginStatusOptions) SetStatus(status string) *UpdateOriginStatusOptions {
	_options.Status = core.StringPtr(status)
	return _options
}

// SetHealthFailureReason : Allow user to set HealthFailureReason
func (_options *UpdateOriginStatusOptions) SetHealthFailureReason(healthFailureReason string) *UpdateOriginStatusOptions {
	_options.HealthFailureReason = core.StringPtr(healthFailureReason)
	return _options
}

// SetXCorrelationID : Allow user to set XCorrelationID
func (_options *UpdateOriginStatusOptions) SetXCorrelationID(xCorrelationID string) *UpdateOriginStatusOptions {
	_options.XCorrelationID = core.StringPtr(xCorrelationID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateOriginStatusOptions) SetHeaders(param map[string]string) *UpdateOriginStatusOptions {
	options.Headers = param
	return options
}

// AppStatus : Application status.
type AppStatus struct {
	// The type of the application.
	Application *string `json:"application" validate:"required"`

	// Whether the application is healthy.
	Health *bool `json:"health" validate:"required"`

	// The customer subnet CRN of the VSI that the application resides in.
	SubnetCrn *string `json:"subnet_crn" validate:"required"`
}

// Constants associated with the AppStatus.Application property.
// The type of the application.
const (
	AppStatus_Application_CustomResolver = "custom-resolver"
)

// NewAppStatus : Instantiate AppStatus (Generic Model Constructor)
func (*HealthcheckVsiV1) NewAppStatus(application string, health bool, subnetCrn string) (_model *AppStatus, err error) {
	_model = &AppStatus{
		Application: core.StringPtr(application),
		Health: core.BoolPtr(health),
		SubnetCrn: core.StringPtr(subnetCrn),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalAppStatus unmarshals an instance of AppStatus from the specified map of raw messages.
func UnmarshalAppStatus(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(AppStatus)
	err = core.UnmarshalPrimitive(m, "application", &obj.Application)
	if err != nil {
		err = core.SDKErrorf(err, "", "application-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "health", &obj.Health)
	if err != nil {
		err = core.SDKErrorf(err, "", "health-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "subnet_crn", &obj.SubnetCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "subnet_crn-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CustomNetwork : Customer network attached to a a healthcheck VSI.
type CustomNetwork struct {
	// The VPC CRN that the customer network resides in.
	Vpc *string `json:"vpc,omitempty"`

	// RIAS subnet ID of the customer network.
	ID *string `json:"id,omitempty"`

	// IPv4 CIDR block allocated to the customer network.
	Ipv4CidrBlock *string `json:"ipv4_cidr_block,omitempty"`

	// The interface address attached to healthcheck VSI in the customer network.
	Ipv4Address *string `json:"ipv4_address,omitempty"`
}

// UnmarshalCustomNetwork unmarshals an instance of CustomNetwork from the specified map of raw messages.
func UnmarshalCustomNetwork(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(CustomNetwork)
	err = core.UnmarshalPrimitive(m, "vpc", &obj.Vpc)
	if err != nil {
		err = core.SDKErrorf(err, "", "vpc-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "ipv4_cidr_block", &obj.Ipv4CidrBlock)
	if err != nil {
		err = core.SDKErrorf(err, "", "ipv4_cidr_block-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "ipv4_address", &obj.Ipv4Address)
	if err != nil {
		err = core.SDKErrorf(err, "", "ipv4_address-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// HealthcheckOrigin : Origin healthy status.
type HealthcheckOrigin struct {
	// healthcheck status.
	Status *string `json:"status" validate:"required"`

	// healthcheck failure reason code (TODO - may add other codes in future), 'SUCCESS' is the only reason code applicable
	// to status 'UP'.
	HealthFailureReason *string `json:"health_failure_reason" validate:"required"`
}

// Constants associated with the HealthcheckOrigin.Status property.
// healthcheck status.
const (
	HealthcheckOrigin_Status_Down = "DOWN"
	HealthcheckOrigin_Status_Up = "UP"
)

// Constants associated with the HealthcheckOrigin.HealthFailureReason property.
// healthcheck failure reason code (TODO - may add other codes in future), 'SUCCESS' is the only reason code applicable
// to status 'UP'.
const (
	HealthcheckOrigin_HealthFailureReason_HttpRedirectionFailure = "HTTP_REDIRECTION_FAILURE"
	HealthcheckOrigin_HealthFailureReason_HttpRequestTimeout = "HTTP_REQUEST_TIMEOUT"
	HealthcheckOrigin_HealthFailureReason_HttpResponseBodyUnexpected = "HTTP_RESPONSE_BODY_UNEXPECTED"
	HealthcheckOrigin_HealthFailureReason_HttpResponseCodeMismatch = "HTTP_RESPONSE_CODE_MISMATCH"
	HealthcheckOrigin_HealthFailureReason_HttpsInsecureSsl = "HTTPS_INSECURE_SSL"
	HealthcheckOrigin_HealthFailureReason_L3Unreachable = "L3_UNREACHABLE"
	HealthcheckOrigin_HealthFailureReason_Success = "SUCCESS"
	HealthcheckOrigin_HealthFailureReason_TcpConnectionReset = "TCP_CONNECTION_RESET"
	HealthcheckOrigin_HealthFailureReason_TcpConnectionTimeout = "TCP_CONNECTION_TIMEOUT"
)

// UnmarshalHealthcheckOrigin unmarshals an instance of HealthcheckOrigin from the specified map of raw messages.
func UnmarshalHealthcheckOrigin(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(HealthcheckOrigin)
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "health_failure_reason", &obj.HealthFailureReason)
	if err != nil {
		err = core.SDKErrorf(err, "", "health_failure_reason-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// HealthcheckVsi : Healthcheck VSI details.
type HealthcheckVsi struct {
	// Unique identifier of a healthcheck VSI document in cloudant.
	ID *string `json:"id,omitempty"`

	// the time when a DNS zone is created.
	CreatedOn *strfmt.DateTime `json:"created_on,omitempty"`

	// the recent time when a DNS zone is modified.
	ModifiedOn *strfmt.DateTime `json:"modified_on,omitempty"`

	// RIAS VSI instance ID.
	VsiID *string `json:"vsi_id,omitempty"`

	// State of the Healthcheck VSI.
	State *string `json:"state,omitempty"`

	// Management address of the healthcheck VSI.
	ManagementAddress *string `json:"management_address,omitempty"`

	// RIAS subnet ID for the management address.
	ManagementSubnet *string `json:"management_subnet,omitempty"`

	// RIAS VSI name.
	Name *string `json:"name,omitempty"`

	// Login credential.
	LoginCredentials *string `json:"login_credentials,omitempty"`

	// VPC region.
	Region *string `json:"region,omitempty"`

	// VPC availability zone.
	Az *string `json:"az,omitempty"`

	// List of customer networks attached to the Healthcheck VSI.
	CustomerNetworks []CustomNetwork `json:"customer_networks,omitempty"`

	// The performance profile name of VSI.
	PerformanceProfile *string `json:"performance_profile,omitempty"`
}

// Constants associated with the HealthcheckVsi.State property.
// State of the Healthcheck VSI.
const (
	HealthcheckVsi_State_Deleted = "DELETED"
	HealthcheckVsi_State_Deprovisioning = "DEPROVISIONING"
	HealthcheckVsi_State_Down = "DOWN"
	HealthcheckVsi_State_Init = "INIT"
	HealthcheckVsi_State_Provisioning = "PROVISIONING"
	HealthcheckVsi_State_Up = "UP"
)

// Constants associated with the HealthcheckVsi.PerformanceProfile property.
// The performance profile name of VSI.
const (
	HealthcheckVsi_PerformanceProfile_Bx216x64 = "bx2-16x64"
	HealthcheckVsi_PerformanceProfile_Bx22x8 = "bx2-2x8"
	HealthcheckVsi_PerformanceProfile_Bx28x32 = "bx2-8x32"
)

// UnmarshalHealthcheckVsi unmarshals an instance of HealthcheckVsi from the specified map of raw messages.
func UnmarshalHealthcheckVsi(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(HealthcheckVsi)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_on", &obj.CreatedOn)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_on-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "modified_on", &obj.ModifiedOn)
	if err != nil {
		err = core.SDKErrorf(err, "", "modified_on-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vsi_id", &obj.VsiID)
	if err != nil {
		err = core.SDKErrorf(err, "", "vsi_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "state", &obj.State)
	if err != nil {
		err = core.SDKErrorf(err, "", "state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "management_address", &obj.ManagementAddress)
	if err != nil {
		err = core.SDKErrorf(err, "", "management_address-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "management_subnet", &obj.ManagementSubnet)
	if err != nil {
		err = core.SDKErrorf(err, "", "management_subnet-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "login_credentials", &obj.LoginCredentials)
	if err != nil {
		err = core.SDKErrorf(err, "", "login_credentials-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "region", &obj.Region)
	if err != nil {
		err = core.SDKErrorf(err, "", "region-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "az", &obj.Az)
	if err != nil {
		err = core.SDKErrorf(err, "", "az-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "customer_networks", &obj.CustomerNetworks, UnmarshalCustomNetwork)
	if err != nil {
		err = core.SDKErrorf(err, "", "customer_networks-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "performance_profile", &obj.PerformanceProfile)
	if err != nil {
		err = core.SDKErrorf(err, "", "performance_profile-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

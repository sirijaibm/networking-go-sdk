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

package healthcheckvsiv1_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/networking-go-sdk/healthcheckvsiv1"
	"github.com/go-openapi/strfmt"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe(`HealthcheckVsiV1`, func() {
	var testServer *httptest.Server
	Describe(`Service constructor tests`, func() {
		It(`Instantiate service client`, func() {
			healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
				Authenticator: &core.NoAuthAuthenticator{},
			})
			Expect(healthcheckVsiService).ToNot(BeNil())
			Expect(serviceErr).To(BeNil())
		})
		It(`Instantiate service client with error: Invalid URL`, func() {
			healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
				URL: "{BAD_URL_STRING",
			})
			Expect(healthcheckVsiService).To(BeNil())
			Expect(serviceErr).ToNot(BeNil())
		})
		It(`Instantiate service client with error: Invalid Auth`, func() {
			healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
				URL: "https://healthcheckvsiv1/api",
				Authenticator: &core.BasicAuthenticator{
					Username: "",
					Password: "",
				},
			})
			Expect(healthcheckVsiService).To(BeNil())
			Expect(serviceErr).ToNot(BeNil())
		})
	})
	Describe(`Service constructor tests using external config`, func() {
		Context(`Using external config, construct service client instances`, func() {
			// Map containing environment variables used in testing.
			var testEnvironment = map[string]string{
				"HEALTHCHECK_VSI_URL": "https://healthcheckvsiv1/api",
				"HEALTHCHECK_VSI_AUTH_TYPE": "noauth",
			}

			It(`Create service client using external config successfully`, func() {
				SetTestEnvironment(testEnvironment)
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1UsingExternalConfig(&healthcheckvsiv1.HealthcheckVsiV1Options{
				})
				Expect(healthcheckVsiService).ToNot(BeNil())
				Expect(serviceErr).To(BeNil())
				ClearTestEnvironment(testEnvironment)

				clone := healthcheckVsiService.Clone()
				Expect(clone).ToNot(BeNil())
				Expect(clone.Service != healthcheckVsiService.Service).To(BeTrue())
				Expect(clone.GetServiceURL()).To(Equal(healthcheckVsiService.GetServiceURL()))
				Expect(clone.Service.Options.Authenticator).To(Equal(healthcheckVsiService.Service.Options.Authenticator))
			})
			It(`Create service client using external config and set url from constructor successfully`, func() {
				SetTestEnvironment(testEnvironment)
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1UsingExternalConfig(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL: "https://testService/api",
				})
				Expect(healthcheckVsiService).ToNot(BeNil())
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService.Service.GetServiceURL()).To(Equal("https://testService/api"))
				ClearTestEnvironment(testEnvironment)

				clone := healthcheckVsiService.Clone()
				Expect(clone).ToNot(BeNil())
				Expect(clone.Service != healthcheckVsiService.Service).To(BeTrue())
				Expect(clone.GetServiceURL()).To(Equal(healthcheckVsiService.GetServiceURL()))
				Expect(clone.Service.Options.Authenticator).To(Equal(healthcheckVsiService.Service.Options.Authenticator))
			})
			It(`Create service client using external config and set url programatically successfully`, func() {
				SetTestEnvironment(testEnvironment)
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1UsingExternalConfig(&healthcheckvsiv1.HealthcheckVsiV1Options{
				})
				err := healthcheckVsiService.SetServiceURL("https://testService/api")
				Expect(err).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService.Service.GetServiceURL()).To(Equal("https://testService/api"))
				ClearTestEnvironment(testEnvironment)

				clone := healthcheckVsiService.Clone()
				Expect(clone).ToNot(BeNil())
				Expect(clone.Service != healthcheckVsiService.Service).To(BeTrue())
				Expect(clone.GetServiceURL()).To(Equal(healthcheckVsiService.GetServiceURL()))
				Expect(clone.Service.Options.Authenticator).To(Equal(healthcheckVsiService.Service.Options.Authenticator))
			})
		})
		Context(`Using external config, construct service client instances with error: Invalid Auth`, func() {
			// Map containing environment variables used in testing.
			var testEnvironment = map[string]string{
				"HEALTHCHECK_VSI_URL": "https://healthcheckvsiv1/api",
				"HEALTHCHECK_VSI_AUTH_TYPE": "someOtherAuth",
			}

			SetTestEnvironment(testEnvironment)
			healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1UsingExternalConfig(&healthcheckvsiv1.HealthcheckVsiV1Options{
			})

			It(`Instantiate service client with error`, func() {
				Expect(healthcheckVsiService).To(BeNil())
				Expect(serviceErr).ToNot(BeNil())
				ClearTestEnvironment(testEnvironment)
			})
		})
		Context(`Using external config, construct service client instances with error: Invalid URL`, func() {
			// Map containing environment variables used in testing.
			var testEnvironment = map[string]string{
				"HEALTHCHECK_VSI_AUTH_TYPE":   "NOAuth",
			}

			SetTestEnvironment(testEnvironment)
			healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1UsingExternalConfig(&healthcheckvsiv1.HealthcheckVsiV1Options{
				URL: "{BAD_URL_STRING",
			})

			It(`Instantiate service client with error`, func() {
				Expect(healthcheckVsiService).To(BeNil())
				Expect(serviceErr).ToNot(BeNil())
				ClearTestEnvironment(testEnvironment)
			})
		})
	})
	Describe(`Regional endpoint tests`, func() {
		It(`GetServiceURLForRegion(region string)`, func() {
			var url string
			var err error
			url, err = healthcheckvsiv1.GetServiceURLForRegion("INVALID_REGION")
			Expect(url).To(BeEmpty())
			Expect(err).ToNot(BeNil())
			fmt.Fprintf(GinkgoWriter, "Expected error: %s\n", err.Error())
		})
	})
	Describe(`EditHealtcheckVsi(editHealtcheckVsiOptions *EditHealtcheckVsiOptions) - Operation response error`, func() {
		editHealtcheckVsiPath := "/healthcheck/vsi/testString"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(editHealtcheckVsiPath))
					Expect(req.Method).To(Equal("PATCH"))
					Expect(req.Header["X-Correlation-Id"]).ToNot(BeNil())
					Expect(req.Header["X-Correlation-Id"][0]).To(Equal(fmt.Sprintf("%v", "testString")))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke EditHealtcheckVsi with error: Operation response processing error`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Construct an instance of the CustomNetwork model
				customNetworkModel := new(healthcheckvsiv1.CustomNetwork)
				customNetworkModel.Vpc = core.StringPtr("crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.ID = core.StringPtr("6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.Ipv4CidrBlock = core.StringPtr("10.10.1.1/24")
				customNetworkModel.Ipv4Address = core.StringPtr("10.10.1.1")

				// Construct an instance of the EditHealtcheckVsiOptions model
				editHealtcheckVsiOptionsModel := new(healthcheckvsiv1.EditHealtcheckVsiOptions)
				editHealtcheckVsiOptionsModel.VsiDocID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.VsiID = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.State = core.StringPtr("PROVISIONING")
				editHealtcheckVsiOptionsModel.ManagementAddress = core.StringPtr("10.10.1.1")
				editHealtcheckVsiOptionsModel.ManagementSubnet = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.Name = core.StringPtr("healthcheck-vsi-us-south-0001")
				editHealtcheckVsiOptionsModel.LoginCredentials = core.StringPtr("credential")
				editHealtcheckVsiOptionsModel.Region = core.StringPtr("us-south")
				editHealtcheckVsiOptionsModel.Az = core.StringPtr("us-south-1")
				editHealtcheckVsiOptionsModel.CustomerNetworks = []healthcheckvsiv1.CustomNetwork{*customNetworkModel}
				editHealtcheckVsiOptionsModel.PerformanceProfile = core.StringPtr("bx2-2x8")
				editHealtcheckVsiOptionsModel.XCorrelationID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := healthcheckVsiService.EditHealtcheckVsi(editHealtcheckVsiOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				healthcheckVsiService.EnableRetries(0, 0)
				result, response, operationErr = healthcheckVsiService.EditHealtcheckVsi(editHealtcheckVsiOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`EditHealtcheckVsi(editHealtcheckVsiOptions *EditHealtcheckVsiOptions)`, func() {
		editHealtcheckVsiPath := "/healthcheck/vsi/testString"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(editHealtcheckVsiPath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					Expect(req.Header["X-Correlation-Id"]).ToNot(BeNil())
					Expect(req.Header["X-Correlation-Id"][0]).To(Equal(fmt.Sprintf("%v", "testString")))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "2d0f862b-67cc-41f3-b6a2-59860d0aa90e", "created_on": "2019-01-01T05:20:00.123Z", "modified_on": "2019-01-01T05:20:00.123Z", "vsi_id": "1407a753-a93f-4bb0-9784-bcfc269ee1b3", "state": "PROVISIONING", "management_address": "10.10.1.1", "management_subnet": "1407a753-a93f-4bb0-9784-bcfc269ee1b3", "name": "healthcheck-vsi-us-south-0001", "login_credentials": "credential", "region": "us-south", "az": "us-south-1", "customer_networks": [{"vpc": "crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6", "id": "6e6cc326-04d1-4c99-a289-efb3ae4193d6", "ipv4_cidr_block": "10.10.1.1/24", "ipv4_address": "10.10.1.1"}], "performance_profile": "bx2-2x8"}`)
				}))
			})
			It(`Invoke EditHealtcheckVsi successfully with retries`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())
				healthcheckVsiService.EnableRetries(0, 0)

				// Construct an instance of the CustomNetwork model
				customNetworkModel := new(healthcheckvsiv1.CustomNetwork)
				customNetworkModel.Vpc = core.StringPtr("crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.ID = core.StringPtr("6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.Ipv4CidrBlock = core.StringPtr("10.10.1.1/24")
				customNetworkModel.Ipv4Address = core.StringPtr("10.10.1.1")

				// Construct an instance of the EditHealtcheckVsiOptions model
				editHealtcheckVsiOptionsModel := new(healthcheckvsiv1.EditHealtcheckVsiOptions)
				editHealtcheckVsiOptionsModel.VsiDocID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.VsiID = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.State = core.StringPtr("PROVISIONING")
				editHealtcheckVsiOptionsModel.ManagementAddress = core.StringPtr("10.10.1.1")
				editHealtcheckVsiOptionsModel.ManagementSubnet = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.Name = core.StringPtr("healthcheck-vsi-us-south-0001")
				editHealtcheckVsiOptionsModel.LoginCredentials = core.StringPtr("credential")
				editHealtcheckVsiOptionsModel.Region = core.StringPtr("us-south")
				editHealtcheckVsiOptionsModel.Az = core.StringPtr("us-south-1")
				editHealtcheckVsiOptionsModel.CustomerNetworks = []healthcheckvsiv1.CustomNetwork{*customNetworkModel}
				editHealtcheckVsiOptionsModel.PerformanceProfile = core.StringPtr("bx2-2x8")
				editHealtcheckVsiOptionsModel.XCorrelationID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := healthcheckVsiService.EditHealtcheckVsiWithContext(ctx, editHealtcheckVsiOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				healthcheckVsiService.DisableRetries()
				result, response, operationErr := healthcheckVsiService.EditHealtcheckVsi(editHealtcheckVsiOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = healthcheckVsiService.EditHealtcheckVsiWithContext(ctx, editHealtcheckVsiOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(editHealtcheckVsiPath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					Expect(req.Header["X-Correlation-Id"]).ToNot(BeNil())
					Expect(req.Header["X-Correlation-Id"][0]).To(Equal(fmt.Sprintf("%v", "testString")))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "2d0f862b-67cc-41f3-b6a2-59860d0aa90e", "created_on": "2019-01-01T05:20:00.123Z", "modified_on": "2019-01-01T05:20:00.123Z", "vsi_id": "1407a753-a93f-4bb0-9784-bcfc269ee1b3", "state": "PROVISIONING", "management_address": "10.10.1.1", "management_subnet": "1407a753-a93f-4bb0-9784-bcfc269ee1b3", "name": "healthcheck-vsi-us-south-0001", "login_credentials": "credential", "region": "us-south", "az": "us-south-1", "customer_networks": [{"vpc": "crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6", "id": "6e6cc326-04d1-4c99-a289-efb3ae4193d6", "ipv4_cidr_block": "10.10.1.1/24", "ipv4_address": "10.10.1.1"}], "performance_profile": "bx2-2x8"}`)
				}))
			})
			It(`Invoke EditHealtcheckVsi successfully`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := healthcheckVsiService.EditHealtcheckVsi(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the CustomNetwork model
				customNetworkModel := new(healthcheckvsiv1.CustomNetwork)
				customNetworkModel.Vpc = core.StringPtr("crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.ID = core.StringPtr("6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.Ipv4CidrBlock = core.StringPtr("10.10.1.1/24")
				customNetworkModel.Ipv4Address = core.StringPtr("10.10.1.1")

				// Construct an instance of the EditHealtcheckVsiOptions model
				editHealtcheckVsiOptionsModel := new(healthcheckvsiv1.EditHealtcheckVsiOptions)
				editHealtcheckVsiOptionsModel.VsiDocID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.VsiID = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.State = core.StringPtr("PROVISIONING")
				editHealtcheckVsiOptionsModel.ManagementAddress = core.StringPtr("10.10.1.1")
				editHealtcheckVsiOptionsModel.ManagementSubnet = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.Name = core.StringPtr("healthcheck-vsi-us-south-0001")
				editHealtcheckVsiOptionsModel.LoginCredentials = core.StringPtr("credential")
				editHealtcheckVsiOptionsModel.Region = core.StringPtr("us-south")
				editHealtcheckVsiOptionsModel.Az = core.StringPtr("us-south-1")
				editHealtcheckVsiOptionsModel.CustomerNetworks = []healthcheckvsiv1.CustomNetwork{*customNetworkModel}
				editHealtcheckVsiOptionsModel.PerformanceProfile = core.StringPtr("bx2-2x8")
				editHealtcheckVsiOptionsModel.XCorrelationID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = healthcheckVsiService.EditHealtcheckVsi(editHealtcheckVsiOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke EditHealtcheckVsi with error: Operation validation and request error`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Construct an instance of the CustomNetwork model
				customNetworkModel := new(healthcheckvsiv1.CustomNetwork)
				customNetworkModel.Vpc = core.StringPtr("crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.ID = core.StringPtr("6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.Ipv4CidrBlock = core.StringPtr("10.10.1.1/24")
				customNetworkModel.Ipv4Address = core.StringPtr("10.10.1.1")

				// Construct an instance of the EditHealtcheckVsiOptions model
				editHealtcheckVsiOptionsModel := new(healthcheckvsiv1.EditHealtcheckVsiOptions)
				editHealtcheckVsiOptionsModel.VsiDocID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.VsiID = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.State = core.StringPtr("PROVISIONING")
				editHealtcheckVsiOptionsModel.ManagementAddress = core.StringPtr("10.10.1.1")
				editHealtcheckVsiOptionsModel.ManagementSubnet = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.Name = core.StringPtr("healthcheck-vsi-us-south-0001")
				editHealtcheckVsiOptionsModel.LoginCredentials = core.StringPtr("credential")
				editHealtcheckVsiOptionsModel.Region = core.StringPtr("us-south")
				editHealtcheckVsiOptionsModel.Az = core.StringPtr("us-south-1")
				editHealtcheckVsiOptionsModel.CustomerNetworks = []healthcheckvsiv1.CustomNetwork{*customNetworkModel}
				editHealtcheckVsiOptionsModel.PerformanceProfile = core.StringPtr("bx2-2x8")
				editHealtcheckVsiOptionsModel.XCorrelationID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := healthcheckVsiService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := healthcheckVsiService.EditHealtcheckVsi(editHealtcheckVsiOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the EditHealtcheckVsiOptions model with no property values
				editHealtcheckVsiOptionsModelNew := new(healthcheckvsiv1.EditHealtcheckVsiOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = healthcheckVsiService.EditHealtcheckVsi(editHealtcheckVsiOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke EditHealtcheckVsi successfully`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Construct an instance of the CustomNetwork model
				customNetworkModel := new(healthcheckvsiv1.CustomNetwork)
				customNetworkModel.Vpc = core.StringPtr("crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.ID = core.StringPtr("6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.Ipv4CidrBlock = core.StringPtr("10.10.1.1/24")
				customNetworkModel.Ipv4Address = core.StringPtr("10.10.1.1")

				// Construct an instance of the EditHealtcheckVsiOptions model
				editHealtcheckVsiOptionsModel := new(healthcheckvsiv1.EditHealtcheckVsiOptions)
				editHealtcheckVsiOptionsModel.VsiDocID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.VsiID = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.State = core.StringPtr("PROVISIONING")
				editHealtcheckVsiOptionsModel.ManagementAddress = core.StringPtr("10.10.1.1")
				editHealtcheckVsiOptionsModel.ManagementSubnet = core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.Name = core.StringPtr("healthcheck-vsi-us-south-0001")
				editHealtcheckVsiOptionsModel.LoginCredentials = core.StringPtr("credential")
				editHealtcheckVsiOptionsModel.Region = core.StringPtr("us-south")
				editHealtcheckVsiOptionsModel.Az = core.StringPtr("us-south-1")
				editHealtcheckVsiOptionsModel.CustomerNetworks = []healthcheckvsiv1.CustomNetwork{*customNetworkModel}
				editHealtcheckVsiOptionsModel.PerformanceProfile = core.StringPtr("bx2-2x8")
				editHealtcheckVsiOptionsModel.XCorrelationID = core.StringPtr("testString")
				editHealtcheckVsiOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := healthcheckVsiService.EditHealtcheckVsi(editHealtcheckVsiOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`UpdateOriginStatus(updateOriginStatusOptions *UpdateOriginStatusOptions) - Operation response error`, func() {
		updateOriginStatusPath := "/healthcheck/vsi/testString/origins/testString"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateOriginStatusPath))
					Expect(req.Method).To(Equal("PATCH"))
					Expect(req.Header["X-Correlation-Id"]).ToNot(BeNil())
					Expect(req.Header["X-Correlation-Id"][0]).To(Equal(fmt.Sprintf("%v", "testString")))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke UpdateOriginStatus with error: Operation response processing error`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Construct an instance of the UpdateOriginStatusOptions model
				updateOriginStatusOptionsModel := new(healthcheckvsiv1.UpdateOriginStatusOptions)
				updateOriginStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.OriginDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Status = core.StringPtr("UP")
				updateOriginStatusOptionsModel.HealthFailureReason = core.StringPtr("SUCCESS")
				updateOriginStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := healthcheckVsiService.UpdateOriginStatus(updateOriginStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				healthcheckVsiService.EnableRetries(0, 0)
				result, response, operationErr = healthcheckVsiService.UpdateOriginStatus(updateOriginStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`UpdateOriginStatus(updateOriginStatusOptions *UpdateOriginStatusOptions)`, func() {
		updateOriginStatusPath := "/healthcheck/vsi/testString/origins/testString"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateOriginStatusPath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					Expect(req.Header["X-Correlation-Id"]).ToNot(BeNil())
					Expect(req.Header["X-Correlation-Id"][0]).To(Equal(fmt.Sprintf("%v", "testString")))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"status": "UP", "health_failure_reason": "SUCCESS"}`)
				}))
			})
			It(`Invoke UpdateOriginStatus successfully with retries`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())
				healthcheckVsiService.EnableRetries(0, 0)

				// Construct an instance of the UpdateOriginStatusOptions model
				updateOriginStatusOptionsModel := new(healthcheckvsiv1.UpdateOriginStatusOptions)
				updateOriginStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.OriginDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Status = core.StringPtr("UP")
				updateOriginStatusOptionsModel.HealthFailureReason = core.StringPtr("SUCCESS")
				updateOriginStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := healthcheckVsiService.UpdateOriginStatusWithContext(ctx, updateOriginStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				healthcheckVsiService.DisableRetries()
				result, response, operationErr := healthcheckVsiService.UpdateOriginStatus(updateOriginStatusOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = healthcheckVsiService.UpdateOriginStatusWithContext(ctx, updateOriginStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateOriginStatusPath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					Expect(req.Header["X-Correlation-Id"]).ToNot(BeNil())
					Expect(req.Header["X-Correlation-Id"][0]).To(Equal(fmt.Sprintf("%v", "testString")))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"status": "UP", "health_failure_reason": "SUCCESS"}`)
				}))
			})
			It(`Invoke UpdateOriginStatus successfully`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := healthcheckVsiService.UpdateOriginStatus(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the UpdateOriginStatusOptions model
				updateOriginStatusOptionsModel := new(healthcheckvsiv1.UpdateOriginStatusOptions)
				updateOriginStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.OriginDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Status = core.StringPtr("UP")
				updateOriginStatusOptionsModel.HealthFailureReason = core.StringPtr("SUCCESS")
				updateOriginStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = healthcheckVsiService.UpdateOriginStatus(updateOriginStatusOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke UpdateOriginStatus with error: Operation validation and request error`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Construct an instance of the UpdateOriginStatusOptions model
				updateOriginStatusOptionsModel := new(healthcheckvsiv1.UpdateOriginStatusOptions)
				updateOriginStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.OriginDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Status = core.StringPtr("UP")
				updateOriginStatusOptionsModel.HealthFailureReason = core.StringPtr("SUCCESS")
				updateOriginStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := healthcheckVsiService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := healthcheckVsiService.UpdateOriginStatus(updateOriginStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the UpdateOriginStatusOptions model with no property values
				updateOriginStatusOptionsModelNew := new(healthcheckvsiv1.UpdateOriginStatusOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = healthcheckVsiService.UpdateOriginStatus(updateOriginStatusOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke UpdateOriginStatus successfully`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Construct an instance of the UpdateOriginStatusOptions model
				updateOriginStatusOptionsModel := new(healthcheckvsiv1.UpdateOriginStatusOptions)
				updateOriginStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.OriginDocID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Status = core.StringPtr("UP")
				updateOriginStatusOptionsModel.HealthFailureReason = core.StringPtr("SUCCESS")
				updateOriginStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateOriginStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := healthcheckVsiService.UpdateOriginStatus(updateOriginStatusOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`UpdateAppStatus(updateAppStatusOptions *UpdateAppStatusOptions) - Operation response error`, func() {
		updateAppStatusPath := "/healthcheck/vsi/testString/application"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateAppStatusPath))
					Expect(req.Method).To(Equal("PATCH"))
					Expect(req.Header["X-Correlation-Id"]).ToNot(BeNil())
					Expect(req.Header["X-Correlation-Id"][0]).To(Equal(fmt.Sprintf("%v", "testString")))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke UpdateAppStatus with error: Operation response processing error`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Construct an instance of the UpdateAppStatusOptions model
				updateAppStatusOptionsModel := new(healthcheckvsiv1.UpdateAppStatusOptions)
				updateAppStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Application = core.StringPtr("custom-resolver")
				updateAppStatusOptionsModel.Health = core.BoolPtr(true)
				updateAppStatusOptionsModel.SubnetCrn = core.StringPtr("crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5")
				updateAppStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := healthcheckVsiService.UpdateAppStatus(updateAppStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				healthcheckVsiService.EnableRetries(0, 0)
				result, response, operationErr = healthcheckVsiService.UpdateAppStatus(updateAppStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`UpdateAppStatus(updateAppStatusOptions *UpdateAppStatusOptions)`, func() {
		updateAppStatusPath := "/healthcheck/vsi/testString/application"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateAppStatusPath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					Expect(req.Header["X-Correlation-Id"]).ToNot(BeNil())
					Expect(req.Header["X-Correlation-Id"][0]).To(Equal(fmt.Sprintf("%v", "testString")))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"application": "custom-resolver", "health": true, "subnet_crn": "crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5"}`)
				}))
			})
			It(`Invoke UpdateAppStatus successfully with retries`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())
				healthcheckVsiService.EnableRetries(0, 0)

				// Construct an instance of the UpdateAppStatusOptions model
				updateAppStatusOptionsModel := new(healthcheckvsiv1.UpdateAppStatusOptions)
				updateAppStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Application = core.StringPtr("custom-resolver")
				updateAppStatusOptionsModel.Health = core.BoolPtr(true)
				updateAppStatusOptionsModel.SubnetCrn = core.StringPtr("crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5")
				updateAppStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := healthcheckVsiService.UpdateAppStatusWithContext(ctx, updateAppStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				healthcheckVsiService.DisableRetries()
				result, response, operationErr := healthcheckVsiService.UpdateAppStatus(updateAppStatusOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = healthcheckVsiService.UpdateAppStatusWithContext(ctx, updateAppStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateAppStatusPath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					Expect(req.Header["X-Correlation-Id"]).ToNot(BeNil())
					Expect(req.Header["X-Correlation-Id"][0]).To(Equal(fmt.Sprintf("%v", "testString")))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"application": "custom-resolver", "health": true, "subnet_crn": "crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5"}`)
				}))
			})
			It(`Invoke UpdateAppStatus successfully`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := healthcheckVsiService.UpdateAppStatus(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the UpdateAppStatusOptions model
				updateAppStatusOptionsModel := new(healthcheckvsiv1.UpdateAppStatusOptions)
				updateAppStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Application = core.StringPtr("custom-resolver")
				updateAppStatusOptionsModel.Health = core.BoolPtr(true)
				updateAppStatusOptionsModel.SubnetCrn = core.StringPtr("crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5")
				updateAppStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = healthcheckVsiService.UpdateAppStatus(updateAppStatusOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke UpdateAppStatus with error: Operation validation and request error`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Construct an instance of the UpdateAppStatusOptions model
				updateAppStatusOptionsModel := new(healthcheckvsiv1.UpdateAppStatusOptions)
				updateAppStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Application = core.StringPtr("custom-resolver")
				updateAppStatusOptionsModel.Health = core.BoolPtr(true)
				updateAppStatusOptionsModel.SubnetCrn = core.StringPtr("crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5")
				updateAppStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := healthcheckVsiService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := healthcheckVsiService.UpdateAppStatus(updateAppStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the UpdateAppStatusOptions model with no property values
				updateAppStatusOptionsModelNew := new(healthcheckvsiv1.UpdateAppStatusOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = healthcheckVsiService.UpdateAppStatus(updateAppStatusOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke UpdateAppStatus successfully`, func() {
				healthcheckVsiService, serviceErr := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(healthcheckVsiService).ToNot(BeNil())

				// Construct an instance of the UpdateAppStatusOptions model
				updateAppStatusOptionsModel := new(healthcheckvsiv1.UpdateAppStatusOptions)
				updateAppStatusOptionsModel.VsiDocID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Application = core.StringPtr("custom-resolver")
				updateAppStatusOptionsModel.Health = core.BoolPtr(true)
				updateAppStatusOptionsModel.SubnetCrn = core.StringPtr("crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5")
				updateAppStatusOptionsModel.XCorrelationID = core.StringPtr("testString")
				updateAppStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := healthcheckVsiService.UpdateAppStatus(updateAppStatusOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`Model constructor tests`, func() {
		Context(`Using a service client instance`, func() {
			healthcheckVsiService, _ := healthcheckvsiv1.NewHealthcheckVsiV1(&healthcheckvsiv1.HealthcheckVsiV1Options{
				URL:           "http://healthcheckvsiv1modelgenerator.com",
				Authenticator: &core.NoAuthAuthenticator{},
			})
			It(`Invoke NewEditHealtcheckVsiOptions successfully`, func() {
				// Construct an instance of the CustomNetwork model
				customNetworkModel := new(healthcheckvsiv1.CustomNetwork)
				Expect(customNetworkModel).ToNot(BeNil())
				customNetworkModel.Vpc = core.StringPtr("crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.ID = core.StringPtr("6e6cc326-04d1-4c99-a289-efb3ae4193d6")
				customNetworkModel.Ipv4CidrBlock = core.StringPtr("10.10.1.1/24")
				customNetworkModel.Ipv4Address = core.StringPtr("10.10.1.1")
				Expect(customNetworkModel.Vpc).To(Equal(core.StringPtr("crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6")))
				Expect(customNetworkModel.ID).To(Equal(core.StringPtr("6e6cc326-04d1-4c99-a289-efb3ae4193d6")))
				Expect(customNetworkModel.Ipv4CidrBlock).To(Equal(core.StringPtr("10.10.1.1/24")))
				Expect(customNetworkModel.Ipv4Address).To(Equal(core.StringPtr("10.10.1.1")))

				// Construct an instance of the EditHealtcheckVsiOptions model
				vsiDocID := "testString"
				editHealtcheckVsiOptionsModel := healthcheckVsiService.NewEditHealtcheckVsiOptions(vsiDocID)
				editHealtcheckVsiOptionsModel.SetVsiDocID("testString")
				editHealtcheckVsiOptionsModel.SetVsiID("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.SetState("PROVISIONING")
				editHealtcheckVsiOptionsModel.SetManagementAddress("10.10.1.1")
				editHealtcheckVsiOptionsModel.SetManagementSubnet("1407a753-a93f-4bb0-9784-bcfc269ee1b3")
				editHealtcheckVsiOptionsModel.SetName("healthcheck-vsi-us-south-0001")
				editHealtcheckVsiOptionsModel.SetLoginCredentials("credential")
				editHealtcheckVsiOptionsModel.SetRegion("us-south")
				editHealtcheckVsiOptionsModel.SetAz("us-south-1")
				editHealtcheckVsiOptionsModel.SetCustomerNetworks([]healthcheckvsiv1.CustomNetwork{*customNetworkModel})
				editHealtcheckVsiOptionsModel.SetPerformanceProfile("bx2-2x8")
				editHealtcheckVsiOptionsModel.SetXCorrelationID("testString")
				editHealtcheckVsiOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(editHealtcheckVsiOptionsModel).ToNot(BeNil())
				Expect(editHealtcheckVsiOptionsModel.VsiDocID).To(Equal(core.StringPtr("testString")))
				Expect(editHealtcheckVsiOptionsModel.VsiID).To(Equal(core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")))
				Expect(editHealtcheckVsiOptionsModel.State).To(Equal(core.StringPtr("PROVISIONING")))
				Expect(editHealtcheckVsiOptionsModel.ManagementAddress).To(Equal(core.StringPtr("10.10.1.1")))
				Expect(editHealtcheckVsiOptionsModel.ManagementSubnet).To(Equal(core.StringPtr("1407a753-a93f-4bb0-9784-bcfc269ee1b3")))
				Expect(editHealtcheckVsiOptionsModel.Name).To(Equal(core.StringPtr("healthcheck-vsi-us-south-0001")))
				Expect(editHealtcheckVsiOptionsModel.LoginCredentials).To(Equal(core.StringPtr("credential")))
				Expect(editHealtcheckVsiOptionsModel.Region).To(Equal(core.StringPtr("us-south")))
				Expect(editHealtcheckVsiOptionsModel.Az).To(Equal(core.StringPtr("us-south-1")))
				Expect(editHealtcheckVsiOptionsModel.CustomerNetworks).To(Equal([]healthcheckvsiv1.CustomNetwork{*customNetworkModel}))
				Expect(editHealtcheckVsiOptionsModel.PerformanceProfile).To(Equal(core.StringPtr("bx2-2x8")))
				Expect(editHealtcheckVsiOptionsModel.XCorrelationID).To(Equal(core.StringPtr("testString")))
				Expect(editHealtcheckVsiOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewUpdateAppStatusOptions successfully`, func() {
				// Construct an instance of the UpdateAppStatusOptions model
				vsiDocID := "testString"
				updateAppStatusOptionsModel := healthcheckVsiService.NewUpdateAppStatusOptions(vsiDocID)
				updateAppStatusOptionsModel.SetVsiDocID("testString")
				updateAppStatusOptionsModel.SetApplication("custom-resolver")
				updateAppStatusOptionsModel.SetHealth(true)
				updateAppStatusOptionsModel.SetSubnetCrn("crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5")
				updateAppStatusOptionsModel.SetXCorrelationID("testString")
				updateAppStatusOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(updateAppStatusOptionsModel).ToNot(BeNil())
				Expect(updateAppStatusOptionsModel.VsiDocID).To(Equal(core.StringPtr("testString")))
				Expect(updateAppStatusOptionsModel.Application).To(Equal(core.StringPtr("custom-resolver")))
				Expect(updateAppStatusOptionsModel.Health).To(Equal(core.BoolPtr(true)))
				Expect(updateAppStatusOptionsModel.SubnetCrn).To(Equal(core.StringPtr("crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5")))
				Expect(updateAppStatusOptionsModel.XCorrelationID).To(Equal(core.StringPtr("testString")))
				Expect(updateAppStatusOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewUpdateOriginStatusOptions successfully`, func() {
				// Construct an instance of the UpdateOriginStatusOptions model
				vsiDocID := "testString"
				originDocID := "testString"
				updateOriginStatusOptionsModel := healthcheckVsiService.NewUpdateOriginStatusOptions(vsiDocID, originDocID)
				updateOriginStatusOptionsModel.SetVsiDocID("testString")
				updateOriginStatusOptionsModel.SetOriginDocID("testString")
				updateOriginStatusOptionsModel.SetStatus("UP")
				updateOriginStatusOptionsModel.SetHealthFailureReason("SUCCESS")
				updateOriginStatusOptionsModel.SetXCorrelationID("testString")
				updateOriginStatusOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(updateOriginStatusOptionsModel).ToNot(BeNil())
				Expect(updateOriginStatusOptionsModel.VsiDocID).To(Equal(core.StringPtr("testString")))
				Expect(updateOriginStatusOptionsModel.OriginDocID).To(Equal(core.StringPtr("testString")))
				Expect(updateOriginStatusOptionsModel.Status).To(Equal(core.StringPtr("UP")))
				Expect(updateOriginStatusOptionsModel.HealthFailureReason).To(Equal(core.StringPtr("SUCCESS")))
				Expect(updateOriginStatusOptionsModel.XCorrelationID).To(Equal(core.StringPtr("testString")))
				Expect(updateOriginStatusOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewAppStatus successfully`, func() {
				application := "custom-resolver"
				health := true
				subnetCrn := "crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5"
				_model, err := healthcheckVsiService.NewAppStatus(application, health, subnetCrn)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
		})
	})
	Describe(`Model unmarshaling tests`, func() {
		It(`Invoke UnmarshalAppStatus successfully`, func() {
			// Construct an instance of the model.
			model := new(healthcheckvsiv1.AppStatus)
			model.Application = core.StringPtr("custom-resolver")
			model.Health = core.BoolPtr(true)
			model.SubnetCrn = core.StringPtr("crn:v1:staging:public:is:us-south-3:a/bcf1865e99742d38d2d5fc3fb80a5496::subnet:0736-a700f01d-179d-4cfe-be26-56b4ff64f0f5")

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *healthcheckvsiv1.AppStatus
			err = healthcheckvsiv1.UnmarshalAppStatus(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalCustomNetwork successfully`, func() {
			// Construct an instance of the model.
			model := new(healthcheckvsiv1.CustomNetwork)
			model.Vpc = core.StringPtr("crn:v1:bluemix:public:is:us-south:a/bcf1865e99742d38d2d5fc3fb80a5496::vpc:r0006-6e6cc326-04d1-4c99-a289-efb3ae4193d6")
			model.ID = core.StringPtr("6e6cc326-04d1-4c99-a289-efb3ae4193d6")
			model.Ipv4CidrBlock = core.StringPtr("10.10.1.1/24")
			model.Ipv4Address = core.StringPtr("10.10.1.1")

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *healthcheckvsiv1.CustomNetwork
			err = healthcheckvsiv1.UnmarshalCustomNetwork(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
	})
	Describe(`Utility function tests`, func() {
		It(`Invoke CreateMockByteArray() successfully`, func() {
			mockByteArray := CreateMockByteArray("VGhpcyBpcyBhIHRlc3Qgb2YgdGhlIGVtZXJnZW5jeSBicm9hZGNhc3Qgc3lzdGVt")
			Expect(mockByteArray).ToNot(BeNil())
		})
		It(`Invoke CreateMockUUID() successfully`, func() {
			mockUUID := CreateMockUUID("9fab83da-98cb-4f18-a7ba-b6f0435c9673")
			Expect(mockUUID).ToNot(BeNil())
		})
		It(`Invoke CreateMockReader() successfully`, func() {
			mockReader := CreateMockReader("This is a test.")
			Expect(mockReader).ToNot(BeNil())
		})
		It(`Invoke CreateMockDate() successfully`, func() {
			mockDate := CreateMockDate("2019-01-01")
			Expect(mockDate).ToNot(BeNil())
		})
		It(`Invoke CreateMockDateTime() successfully`, func() {
			mockDateTime := CreateMockDateTime("2019-01-01T12:00:00.000Z")
			Expect(mockDateTime).ToNot(BeNil())
		})
	})
})

//
// Utility functions used by the generated test code
//

func CreateMockByteArray(encodedString string) *[]byte {
	ba, err := base64.StdEncoding.DecodeString(encodedString)
	if err != nil {
		panic(err)
	}
	return &ba
}

func CreateMockUUID(mockData string) *strfmt.UUID {
	uuid := strfmt.UUID(mockData)
	return &uuid
}

func CreateMockReader(mockData string) io.ReadCloser {
	return io.NopCloser(bytes.NewReader([]byte(mockData)))
}

func CreateMockDate(mockData string) *strfmt.Date {
	d, err := core.ParseDate(mockData)
	if err != nil {
		return nil
	}
	return &d
}

func CreateMockDateTime(mockData string) *strfmt.DateTime {
	d, err := core.ParseDateTime(mockData)
	if err != nil {
		return nil
	}
	return &d
}

func SetTestEnvironment(testEnvironment map[string]string) {
	for key, value := range testEnvironment {
		os.Setenv(key, value)
	}
}

func ClearTestEnvironment(testEnvironment map[string]string) {
	for key := range testEnvironment {
		os.Unsetenv(key)
	}
}

/*
 * (C) Copyright IBM Corp. 2026.
 */
package healthcheckvsiv1_test

import (
	"fmt"
	"os"

	"github.com/IBM/go-sdk-core/v5/core"
	. "github.com/IBM/networking-go-sdk/healthcheckvsiv1"
	"github.com/joho/godotenv"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

const configFile = "../pdns.env"

var configLoaded bool = true

func shouldSkipTest() {
	if !configLoaded {
		Skip("External configuration is not available, skipping...")
	}
}

var _ = Describe(`healthcheckvsiv1`, func() {
	if _, err := os.Stat(configFile); err != nil {
		configLoaded = false
	}

	err := godotenv.Load(configFile)
	if err != nil {
		configLoaded = false
	}

	authenticator := &core.IamAuthenticator{
		ApiKey: os.Getenv("DNS_SVCS_APIKEY"),
		URL:    os.Getenv("DNS_SVCS_AUTH_URL"),
	}
	serviceURL := os.Getenv("DNS_SVCS_API_ENDPOINT")
	globalOptions := &HealthcheckVsiV1Options{
		ServiceName:   DefaultServiceName,
		URL:           serviceURL,
		Authenticator: authenticator,
	}

	service, serviceErr := NewHealthcheckVsiV1(globalOptions)
	if serviceErr != nil {
		fmt.Println(serviceErr)
	}

	Describe(`healthcheckvsiv1_test`, func() {
		Context(`healthcheckvsiv1_test`, func() {
			BeforeEach(func() {
				shouldSkipTest()
			})
			AfterEach(func() {
				shouldSkipTest()
			})

			It(`EditHealtcheckVsi`, func() {
				Skip("Skipping")

				vsiDocID := "test-vsi-doc-id"
				options := service.NewEditHealtcheckVsiOptions(vsiDocID)
				options.SetVsiID("test-vsi-id")
				options.SetState(EditHealtcheckVsiOptions_State_Up)
				options.SetManagementAddress("10.0.0.1")
				options.SetManagementSubnet("subnet-123")
				options.SetName("test-vsi")
				options.SetRegion("us-south")
				options.SetAz("us-south-1")
				options.SetPerformanceProfile(EditHealtcheckVsiOptions_PerformanceProfile_Bx22x8)

				result, response, operationErr := service.EditHealtcheckVsi(options)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())
			})

			It(`UpdateOriginStatus`, func() {
				Skip("Skipping")

				vsiDocID := "test-vsi-doc-id"
				originDocID := "test-origin-doc-id"
				options := service.NewUpdateOriginStatusOptions(vsiDocID, originDocID)
				options.SetStatus(UpdateOriginStatusOptions_Status_Up)
				options.SetHealthFailureReason(UpdateOriginStatusOptions_HealthFailureReason_Success)

				result, response, operationErr := service.UpdateOriginStatus(options)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())
			})

			It(`UpdateAppStatus`, func() {
				Skip("Skipping")

				vsiDocID := "test-vsi-doc-id"
				options := service.NewUpdateAppStatusOptions(vsiDocID)
				options.SetApplication(UpdateAppStatusOptions_Application_CustomResolver)
				options.SetHealth(true)
				options.SetSubnetCrn("crn:v1:bluemix:public:is:us-south-1:a/123456::subnet:subnet-123")

				result, response, operationErr := service.UpdateAppStatus(options)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())
			})
		})
	})
})

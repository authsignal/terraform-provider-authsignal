package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// The Management API takes a sending window above 0, so a cooldown of a few seconds is a value a
// tenant can hold and the configuration has to be able to set.
func TestPlanAcceptsASendingWindowUnderAMinute(t *testing.T) {
	skipUnlessAcceptance(t)

	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{writeOnlyTerraform},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "authsignal_email_otp_authenticator_configuration" "email_otp" {
  email_provider = "WEBHOOK"
  webhook_url    = "https://example.com/hook"

  sending_rate_limit_configurations = [
    { rate_limit = 1, window_in_minutes = 10 / 60 },
  ]
}

resource "authsignal_sms_authenticator_configuration" "sms" {
  sms_provider = "WEBHOOK"
  webhook_url  = "https://example.com/hook"

  sending_rate_limit_configurations = [
    { rate_limit = 1, window_in_minutes = 5 / 60 },
  ]
}

resource "authsignal_push_authenticator_configuration" "push" {
  push_provider = "WEBHOOK"
  webhook_url   = "https://example.com/hook"

  sending_rate_limit_configurations = [
    { rate_limit = 1, window_in_minutes = 0.5 },
  ]
}
`,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestPlanRejectsASendingWindowOfZero(t *testing.T) {
	skipUnlessAcceptance(t)

	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{writeOnlyTerraform},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "authsignal_email_otp_authenticator_configuration" "email_otp" {
  email_provider = "WEBHOOK"
  webhook_url    = "https://example.com/hook"

  sending_rate_limit_configurations = [
    { rate_limit = 1, window_in_minutes = 0 },
  ]
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Expected a window greater than 0 minutes`),
			},
		},
	})
}

// The API still requires a submission window of at least 1 minute.
func TestPlanRejectsASubmissionWindowUnderAMinute(t *testing.T) {
	skipUnlessAcceptance(t)

	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{writeOnlyTerraform},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "authsignal_email_otp_authenticator_configuration" "email_otp" {
  email_provider = "WEBHOOK"
  webhook_url    = "https://example.com/hook"

  submission_rate_limit_configuration = {
    rate_limit        = 5
    window_in_minutes = 0.5
  }
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`window_in_minutes value must be\s+between 1\.000000 and 1440\.000000`),
			},
		},
	})
}

const cooldownEmailOtpJson = `{"authenticatorId":"auth_email","isActive":true,"verificationMethod":"EMAIL_OTP",` +
	`"emailProvider":"WEBHOOK","webhookUrl":"https://example.com/hook",` +
	`"sendingRateLimitConfigurations":[{"rateLimit":1,"windowInMinutes":0.16666666666666666}],"defaults":{"isActive":true}}`

func cooldownEmailOtpConfig(window string) string {
	return `
resource "authsignal_email_otp_authenticator_configuration" "email_otp" {
  email_provider = "WEBHOOK"
  webhook_url    = "https://example.com/hook"

  sending_rate_limit_configurations = [
    { rate_limit = 1, window_in_minutes = ` + window + ` },
  ]
}
`
}

// A tenant whose cooldown was set in the portal holds a window such as 10 / 60. The configuration
// generated for it has to pass validation and plan clean, or the only plan left removes the limit.
func TestPlanAfterImportIsCleanForASendingWindowUnderAMinute(t *testing.T) {
	skipUnlessAcceptance(t)

	_, stub := newStubAPI(t, map[string][]stubResponse{
		emailOtpGetRoute: okResponse(cooldownEmailOtpJson),
	})
	t.Setenv("AUTHSIGNAL_HOST", stub.url)

	generated := cooldownEmailOtpConfig("0.16666666666666666")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             generated,
				ResourceName:       emailOtpAddress,
				ImportState:        true,
				ImportStateId:      emailOtpAuthenticatorSlug,
				ImportStatePersist: true,
			},
			{
				Config:   generated,
				PlanOnly: true,
			},
		},
	})

	stub.assertNotCalled(t, emailOtpPatchRoute)
}

// 10 / 60 has no exact float, so the API's answer differs from the configuration in its last digits.
// The plan after the apply still has to be clean.
func TestApplyOfASendingWindowWrittenAsAFractionLeavesACleanPlan(t *testing.T) {
	skipUnlessAcceptance(t)

	_, stub := newStubAPI(t, map[string][]stubResponse{
		emailOtpCreateRoute: okResponse(cooldownEmailOtpJson),
		emailOtpGetRoute:    okResponse(cooldownEmailOtpJson),
		emailOtpDeleteRoute: okResponse(`{}`),
	})
	t.Setenv("AUTHSIGNAL_HOST", stub.url)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cooldownEmailOtpConfig("10 / 60"),
			},
			{
				Config:   cooldownEmailOtpConfig("10 / 60"),
				PlanOnly: true,
			},
		},
	})

	stub.assertNotCalled(t, emailOtpPatchRoute)
}

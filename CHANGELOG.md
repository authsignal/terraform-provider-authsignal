## 4.0.0 (Unreleased)

See the [v4 upgrade guide](https://registry.terraform.io/providers/authsignal/authsignal/latest/docs/guides/version-4-upgrade) before upgrading.

BREAKING CHANGES:

* A rate limit or webhook block that the configuration leaves out is removed from the tenant. This covers `submission_rate_limit_configuration` and `sending_rate_limit_configurations` on `authsignal_email_otp_authenticator_configuration`, those two and `prefix_rate_limit_configurations` on `authsignal_sms_authenticator_configuration`, `sending_rate_limit_configurations` on `authsignal_push_authenticator_configuration`, and `log_events_webhook_config` and `authenticator_events_webhook_config` on `authsignal_tenant_settings`. ([#67](https://github.com/authsignal/terraform-provider-authsignal/pull/67))
* resource/authsignal_sms_authenticator_configuration: `prefix_rate_limit_configurations = []` fails the plan. Leave the block out to remove the prefix limits. ([#67](https://github.com/authsignal/terraform-provider-authsignal/pull/67))
* A plan fails when the tenant has a value for a setting the configuration leaves out, unless the value is the setting's default. There is no option to turn the check off. ([#68](https://github.com/authsignal/terraform-provider-authsignal/pull/68), [#71](https://github.com/authsignal/terraform-provider-authsignal/pull/71))
* provider: `host` must start with `https://`. Plain `http` is allowed only for a loopback address. ([#61](https://github.com/authsignal/terraform-provider-authsignal/pull/61))
* resource/authsignal_rule: a refresh or an import fails for a rule of a `FLOW` action. Manage it in `authsignal_flow`. ([#60](https://github.com/authsignal/terraform-provider-authsignal/pull/60))
* A plan fails when the configured provider's credential block is missing from `authsignal_email_otp_authenticator_configuration`, `authsignal_sms_authenticator_configuration` or `authsignal_push_authenticator_configuration`. ([#63](https://github.com/authsignal/terraform-provider-authsignal/pull/63))
* The current provider's credential block is read from the tenant. A member the configuration leaves out is cleared, and under push `DEFAULT`, APNs and Firebase credentials the configuration leaves out are removed. Firebase credentials held under `WEBHOOK` are removed too. ([#74](https://github.com/authsignal/terraform-provider-authsignal/pull/74), [#78](https://github.com/authsignal/terraform-provider-authsignal/pull/78))
* A `webhook_url` the tenant holds under a provider other than `WEBHOOK` is removed. ([#77](https://github.com/authsignal/terraform-provider-authsignal/pull/77))
* A plan that destroys `authsignal_tenant_settings`, `authsignal_theme` or `authsignal_pre_built_ui_settings` fails. Use a `removed` block with `destroy = false` to stop managing one. ([#73](https://github.com/authsignal/terraform-provider-authsignal/pull/73))
* resource/authsignal_value_list: `item_type` is required, and changing it replaces the list. Setting the items to `[]` fails the plan. ([#75](https://github.com/authsignal/terraform-provider-authsignal/pull/75))

NOTES:

* The provider is built with Go 1.26. Releases no longer include a `windows/arm` build, because Go 1.26 removed that port. ([#86](https://github.com/authsignal/terraform-provider-authsignal/pull/86))

ENHANCEMENTS:

* `window_in_minutes` of a sending rate limit accepts a value above 0, so a limit can cover less than a minute. ([#84](https://github.com/authsignal/terraform-provider-authsignal/pull/84))
* resource/authsignal_flow: creating a flow for an action that already exists says to import it. ([#62](https://github.com/authsignal/terraform-provider-authsignal/pull/62))

BUG FIXES:

* resource/authsignal_rule: a rule deleted outside Terraform is recreated by the next apply. ([#66](https://github.com/authsignal/terraform-provider-authsignal/pull/66))
* data-source/authsignal_rule: reading a deleted rule fails instead of returning it. ([#66](https://github.com/authsignal/terraform-provider-authsignal/pull/66))

---
page_title: "Upgrading to v4"
subcategory: ""
description: |-
  Upgrading the Authsignal provider from v3 to v4.
---

# Upgrading to v4

v4 makes the configuration the whole truth about a tenant. For everything the provider manages, a
plan now shows every difference between the configuration and the tenant, and an apply leaves the
tenant matching the configuration.

On v3, a setting the configuration left out kept whatever the tenant had. A change made in the
portal never showed in a plan, and a new tenant built from the same configuration came out
different. On v4, such a setting either fails the plan or is removed by the apply. So a
configuration that planned clean on v3 can fail on v4, and the first apply can change the tenant.

A version constraint such as `~> 3.12` stays on v3 until you change it.

## Read this before upgrading

**The first apply on v4 removes every rate limit and webhook that the tenant has and the
configuration leaves out.** Rate limits are a security control, so check for them before you apply.

These blocks kept the tenant's value on v3 when the configuration left them out. On v4 the
configuration owns them:

| Resource | Blocks |
| --- | --- |
| `authsignal_email_otp_authenticator_configuration` | `submission_rate_limit_configuration`, `sending_rate_limit_configurations` |
| `authsignal_sms_authenticator_configuration` | `submission_rate_limit_configuration`, `sending_rate_limit_configurations`, `prefix_rate_limit_configurations` |
| `authsignal_push_authenticator_configuration` | `sending_rate_limit_configurations` |
| `authsignal_tenant_settings` | `log_events_webhook_config`, `authenticator_events_webhook_config` |

A block the tenant has and the configuration leaves out shows in the first plan as a removal:

```
  ~ resource "authsignal_sms_authenticator_configuration" "sms" {
      - sending_rate_limit_configurations   = [
          - {
              - rate_limit        = 5 -> null
              - window_in_minutes = 10 -> null
            },
        ] -> null
      - submission_rate_limit_configuration = {
          - rate_limit        = 10 -> null
          - window_in_minutes = 5 -> null
        } -> null
    }
```

These blocks only show in the plan. The error described under
[Settings missing from the configuration](#settings-missing-from-the-configuration-fail-the-plan)
doesn't list them.

Read the first plan for every `-> null`. Unless the setting is meant to go, add the block to the
configuration with the values the plan shows:

```diff
 resource "authsignal_sms_authenticator_configuration" "sms" {
   sms_provider = "TWILIO"
+
+  sending_rate_limit_configurations = [
+    { rate_limit = 5, window_in_minutes = 10 },
+  ]
+
+  submission_rate_limit_configuration = {
+    rate_limit        = 10
+    window_in_minutes = 5
+  }
 }
```

From then on, removing one of these blocks from the configuration removes it from the tenant. On
v3 that planned a change on every run and never cleared it.

`prefix_rate_limit_configurations = []` now fails the plan. Leave the block out to remove the
prefix limits.

## Upgrade steps

1. Change the provider's version constraint to `~> 4.0`.
2. Run `terraform init -upgrade` and commit `.terraform.lock.hcl`.
3. Plan against a non-production tenant first. Fix each error and check each `-> null`, as the
   sections below describe, until the plan shows only the changes you expect.
4. Then plan your other environments. A setting that differs between tenants shows there as a
   change or a new error, so expect a follow-up change before production applies.

The [Terraform guides](https://docs.authsignal.com/knowledge-base/terraform/overview) in the
Authsignal documentation cover running one configuration across several tenants.

State written by v3 works as it is. There is no state migration, apart from
[rules of `FLOW` actions](#rules-of-flow-actions).

Run the first plan with a refresh, which is Terraform's default. The provider reads each
resource's defaults from the Management API when a plan refreshes, and state written by v3 doesn't
hold them yet. With `-refresh=false`, the first plan reports settings that are at their default.

To go back, change the constraint to the v3 release you were on, run `terraform init -upgrade`,
and restore the v3 configuration. State written by v4 works with v3. Going back doesn't restore
anything a v4 apply removed.

## Settings missing from the configuration fail the plan

Some settings can't be removed from a tenant, only changed. When the configuration leaves one out,
the tenant keeps its value. On v4 the plan fails when that value isn't the default:

```
Error: Settings Missing From the Configuration

  with authsignal_passkey_authenticator_configuration.passkey,
  on main.tf line 18, in resource "authsignal_passkey_authenticator_configuration" "passkey":
  18: resource "authsignal_passkey_authenticator_configuration" "passkey" {

The tenant has values for these settings, but the configuration doesn't set
them:

  is_active                     = false             # default: true
  passkey_registration_hints    = ["security-key"]  # no default
  user_verification_requirement = "required"        # default: "preferred"

Changes made to them outside Terraform won't show in a plan, and a tenant
built from this configuration won't get these values. Add them to the
configuration.
```

Without this, a setting changed in the portal in one environment never reaches the others, and
deleting a line from the configuration plans `No changes` while the tenant keeps the old value.

There is no option to turn the check off.

To fix it, copy the lines from the error into the resource:

```diff
 resource "authsignal_passkey_authenticator_configuration" "passkey" {
   relying_party    = "example.com"
   expected_origins = ["https://example.com"]
+
+  is_active                     = false
+  passkey_registration_hints    = ["security-key"]
+  user_verification_requirement = "required"
 }
```

When a value is meant to differ between environments, make it a variable:

```hcl
variable "passkey_user_verification_requirement" {
  type = string
}

resource "authsignal_passkey_authenticator_configuration" "passkey" {
  relying_party    = "example.com"
  expected_origins = ["https://example.com"]

  user_verification_requirement = var.passkey_user_verification_requirement
}
```

A setting passes when the tenant has no value for it, or when the value matches its default. Most
tenants only see the settings that were changed in the portal. These are the settings the check
covers:

| Resource | Setting | Has a default |
| --- | --- | --- |
| `authsignal_email_otp_authenticator_configuration` | `is_active` | Yes |
| | `allowed_custom_email_variables` | No |
| `authsignal_sms_authenticator_configuration` | `is_active` | Yes |
| | `allowed_custom_sms_variables` | No |
| | `sms_country_codes` | No |
| | `default_country_code` | No |
| `authsignal_push_authenticator_configuration` | `is_active` | Yes |
| | `require_app_attestation` | Yes |
| | `credential_lifetime_in_minutes` | Yes |
| | `app_attestation_failure_mode` | No |
| `authsignal_passkey_authenticator_configuration` | `is_active` | Yes |
| | `user_verification_requirement` | Yes |
| | `prevent_removing_last_passkey` | Yes |
| | `authenticator_attachment` | No |
| | `passkey_registration_hints` | No |
| `authsignal_tenant_settings` | `token_duration_in_minutes` | Yes |
| | `ip_whitelist` | No |
| | `authenticator_events_webhook_config.include_credential_public_key` | No |
| `authsignal_pre_built_ui_settings` | `hide_success_screen_on_enrollment` | Yes |
| `authsignal_theme` | `container.exit_position` | No |

A setting with no default fails the plan whenever the tenant has a value for it.
`include_credential_public_key` is checked when the configuration sets its block.
`container.exit_position` is also checked when the configuration leaves `container` out, because
the rest of the container can be removed and the exit position can't.

The check also runs:

- On a plan with an `import` block, so an import lists every setting the configuration misses.
- On the first plan that creates `authsignal_tenant_settings` or
  `authsignal_pre_built_ui_settings`. Every tenant already has these, so the plan reads the tenant
  and fails before anything is written.

The error blocks every other change in the same configuration until it's fixed. If an unrelated
change can't wait, `terraform apply -target=<address>` applies that one resource.

### Day to day on v4

These now fail a plan:

- Deleting a line for one of the settings above. To go back to the default, set the default value
  in the configuration.
- A change in the portal to a setting the configuration leaves out.
- Pointing the configuration at another tenant that has different values.
- A v4 minor release that adds a setting to a resource, for a tenant whose value for it isn't the
  default. The CHANGELOG names each such setting under NOTES.

## The host must use HTTPS

`host` and `AUTHSIGNAL_HOST` must start with `https://`, because the provider sends the API secret
with every request. Plain `http` is allowed only for a loopback address such as `localhost`.

```
Error: Insecure Authsignal API Host
```

If a configuration ever used an `http://` host, rotate the Management API secret.

## Rules of FLOW actions

`authsignal_rule` manages the rules of a `CLASSIC` action. A `FLOW` action's rules belong to its
flow, so on v4 a refresh or an import fails for an `authsignal_rule` whose action is a `FLOW`
action.

For a rule like that already in state, replace its resource block with a `removed` block, and
manage the rule in the `flow` document of the action's `authsignal_flow` resource:

```hcl
removed {
  from = authsignal_rule.example

  lifecycle {
    destroy = false
  }
}
```

Don't destroy the resource. That deletes the rule from the flow.

## Credentials are required at plan time

A plan fails when the configured provider's credential block is missing. On v3 a create failed at
apply, and an update relied on the credentials stored in the tenant.

| Resource | Provider | Block |
| --- | --- | --- |
| `authsignal_email_otp_authenticator_configuration` | `BIRD` | `bird_email_credentials` |
| | `MAILGUN` | `mailgun_email_credentials` |
| | `MAILJET` | `mailjet_email_credentials` |
| | `MANDRILL` | `mandrill_email_credentials` |
| | `SENDGRID` | `sendgrid_email_credentials` |
| | `SMTP` | `smtp_email_credentials` |
| `authsignal_sms_authenticator_configuration` | `BIRD` | `bird_sms_credentials` |
| | `MESSAGE_MEDIA` | `message_media_credentials` |
| | `MODICA_GROUP` | `modica_group_credentials` |
| | `TNZ` | `tnz_credentials` |
| | `TWILIO` | `twilio_credentials` |
| `authsignal_push_authenticator_configuration` | `FIREBASE` | `fcm_credentials` |
| | `DEFAULT` | At least one of `apns_credentials` and `fcm_credentials` |

A configuration that left its credentials to the portal fails until it adds the block. Pass each
secret in through an ephemeral variable, and set the block's version attribute:

```hcl
variable "sendgrid_api_key" {
  type      = string
  ephemeral = true
  sensitive = true
}

resource "authsignal_email_otp_authenticator_configuration" "email_otp" {
  email_provider = "SENDGRID"

  sendgrid_email_credentials = {
    api_key     = var.sendgrid_api_key
    template_id = "d-00000000000000000000000000000000"
    from_email  = "noreply@example.com"
  }

  sendgrid_email_credentials_version = "1"
}
```

The secret is sent when the resource is created and whenever the version attribute changes. It is
never stored in state.

Configuration written by `terraform plan -generate-config-out` includes a credential block's
readable members and leaves each secret `null`, so it passes this check. A block with only a
secret, such as `fcm_credentials`, is written as `null`. Add it by hand.

## Credential blocks are compared with the tenant

The provider now reads the current provider's credential block from the tenant on every refresh.
The first plan on v4 can show changes:

- A value the configuration gets wrong shows as a change.
- A member the tenant has and the configuration leaves out shows as a removal, and the apply
  clears it.

With `push_provider = "DEFAULT"`, APNs or Firebase credentials that the tenant has and the
configuration leaves out are removed. Firebase credentials that a tenant still holds under
`WEBHOOK` are removed too. State can't hold `fcm_credentials`, so the plan shows the Firebase
credentials as `fcm_project_id` and `fcm_client_email` going to `null`:

```
  ~ resource "authsignal_push_authenticator_configuration" "push" {
      - fcm_client_email = "firebase-adminsdk@example.iam.gserviceaccount.com" -> null
      - fcm_project_id   = "example" -> null
    }
```

**Applying that plan stops push to Android devices.** Add `fcm_credentials` to the configuration
first if the tenant's Firebase credentials are in use.

## Leftover webhook URLs are removed

A tenant can hold a `webhook_url` under a provider other than `WEBHOOK`, for example after SMS was
switched away from `WEBHOOK` in the portal. The first plan on v4 shows `webhook_url` going to
`null`, and the apply removes it. Delivery doesn't change, because only `WEBHOOK` uses the URL.

## Destroying tenant settings, the theme or pre-built UI settings fails the plan

The Management API can't delete a tenant's settings, theme or pre-built UI settings, so on v4 a
plan that destroys one of these resources fails:

```
Error: Can't Destroy authsignal_tenant_settings
```

To stop managing one, replace its resource block with a `removed` block. The tenant keeps its
current settings:

```hcl
removed {
  from = authsignal_tenant_settings.tenant_settings

  lifecycle {
    destroy = false
  }
}
```

If the resource has an `import` block, delete it in the same change. Terraform fails with
"Resource has no configuration" when an `import` block points at a resource that a `removed`
block has replaced.

## Value lists need an item type

`item_type` is now required on `authsignal_value_list`, and it has to match the items attribute:

```diff
 resource "authsignal_value_list" "blocked_countries" {
   name      = "Blocked countries"
   is_active = true
+  item_type = "string"

   value_list_items_strings = ["AQ"]
 }
```

Changing `item_type` replaces the list. v3 created every empty list as a string list, so
`item_type = "number"` on one of those plans a replacement. The new list keeps its alias, because
the alias comes from the name.

Setting the items to `[]` fails the plan. Leave the items attribute out for an empty list.

## Known issues

v4 doesn't fix these. In each one, a plan still doesn't match the tenant.

### A misspelt key plans as a removal

Terraform drops a key that a block doesn't define before the provider sees it, without an error.
A misspelt optional setting therefore plans as the setting being removed. Check every `-> null`
in a plan before applying it.

### Rules added outside Terraform

A rule added to a `CLASSIC` action outside Terraform doesn't show in a plan, and an apply doesn't
remove it. Such a rule can change the outcome of an action that Terraform manages.

### Settings without an attribute

A tenant has some settings that no resource has an attribute for yet, such as which events an
authenticator events webhook receives. A plan doesn't show them, and an apply leaves them as they
are. Removing `authenticator_events_webhook_config` from the configuration removes the webhook
along with every setting it has.

### Rule priorities after a delete

After a rule is deleted, the Management API renumbers the action's other rules, and the next plan
shows their priorities changing. Applying that plan can fail with "There is already another rule
with priority", depending on the order Terraform updates the rules in. If it does, apply again.
Each apply updates the rules it can, so repeating it completes the change.

### A fractional window can plan one change

`window_in_minutes` accepts fractions, and most fractions, such as `0.1` or `10 / 60`, have no
exact floating-point value. When such a window was set outside Terraform, or has just been
imported, the first plan shows the resource changing even though the configuration has the same
value. The apply changes nothing on the tenant, and the next plan is clean. A window such as `0.5`
or `0.25` isn't affected.

## Other changes

The [CHANGELOG](https://github.com/authsignal/terraform-provider-authsignal/blob/main/CHANGELOG.md)
lists the fixes in this release that need no change to a configuration.

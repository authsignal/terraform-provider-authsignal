# A tenant has one set of pre-built UI settings, so the provider ignores the import ID and "" works here.
# In an import block, use a non-empty placeholder instead, such as id = "pre_built_ui_settings", because Terraform rejects an empty id.
terraform import authsignal_pre_built_ui_settings.pre_built_ui_settings ""

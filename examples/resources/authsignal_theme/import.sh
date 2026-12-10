# A tenant has one theme, so the provider ignores the import ID and "" works here.
# In an import block, use a non-empty placeholder instead, such as id = "theme", because Terraform rejects an empty id.
terraform import authsignal_theme.theme ""

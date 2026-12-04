package hr.foi.air.sevenpay.ui.admin.users

import hr.foi.air.sevenpay.core.model.Role
import hr.foi.air.sevenpay.core.model.User

data class EditUserUiState(
    val user: User? = null,
    val selectedRole: Role = Role.MERCHANT,
    val isSaving: Boolean = false,
    val isSaved: Boolean = false,
    val error: String? = null
) {
    val hasChanges: Boolean
        get() = user != null && selectedRole != user.role
}
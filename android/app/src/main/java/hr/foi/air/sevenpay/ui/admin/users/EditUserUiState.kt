package hr.foi.air.sevenpay.ui.admin.users

import hr.foi.air.sevenpay.core.model.Role
import hr.foi.air.sevenpay.core.model.User

data class EditUserUiState(
    val user: User? = null,
    val firstName: String = "",
    val lastName: String = "",
    val username: String = "",
    val newPassword: String = "",
    val selectedRole: Role = Role.MERCHANT,
    val isSaving: Boolean = false,
    val isSaved: Boolean = false,
    val error: String? = null,
    val fieldErrors: Map<String, String> = emptyMap()
) {
    val hasDataChanges: Boolean
        get() = user != null && (
                firstName.trim() != user.firstName ||
                        lastName.trim() != user.lastName ||
                        username.trim() != user.username ||
                        newPassword.isNotEmpty()
                )

    val hasRoleChange: Boolean
        get() = user != null && selectedRole != user.role


    val hasChanges: Boolean
        get() = hasDataChanges || hasRoleChange
}
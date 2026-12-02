package hr.foi.air.sevenpay.ui.admin.users

import hr.foi.air.sevenpay.core.model.Role

data class CreateUserUiState(
    val firstName: String = "",
    val lastName: String = "",
    val username: String = "",
    val password: String = "",
    val role: Role = Role.MERCHANT,
    val isSubmitting: Boolean = false,
    val isCreated: Boolean = false,
    val fieldErrors: Map<String, String> = emptyMap(),
    val generalError: String? = null
)
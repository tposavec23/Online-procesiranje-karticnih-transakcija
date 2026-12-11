package hr.foi.air.sevenpay.core.network.model

data class UpdateUserRequest(
    val firstName: String,
    val lastName: String,
    val username: String,
    val password: String? = null
)
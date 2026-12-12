package hr.foi.air.sevenpay.core.network.model

data class LoginRequest(
    val username: String,
    val password: String
)
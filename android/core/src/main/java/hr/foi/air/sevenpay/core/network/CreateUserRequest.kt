package hr.foi.air.sevenpay.core.network

import hr.foi.air.sevenpay.core.model.Role

data class CreateUserRequest(
    val firstName: String,
    val lastName: String,
    val username: String,
    val password: String,
    val role: Role
)
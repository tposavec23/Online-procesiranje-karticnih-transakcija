package hr.foi.air.sevenpay.core.exception

class CreateUserException(
    val field: String?,
    val code: String
) : Exception("Create user failed: ${field ?: "general"} $code")
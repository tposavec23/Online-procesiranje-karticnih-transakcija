package hr.foi.air.sevenpay.core.exception

class UpdateUserException(
    val field: String?,
    val code: String
) : Exception("Update user failed: ${field ?: "general"} $code")
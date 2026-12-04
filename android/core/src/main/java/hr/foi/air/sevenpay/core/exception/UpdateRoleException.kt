package hr.foi.air.sevenpay.core.exception

class UpdateRoleException(
    val code: Int
) : Exception("Update role failed: HTTP $code")
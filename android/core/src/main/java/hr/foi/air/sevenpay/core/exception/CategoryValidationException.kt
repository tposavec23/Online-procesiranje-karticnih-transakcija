package hr.foi.air.sevenpay.core.exception

class CategoryValidationException(
    val field: String?,
    val code: String?
) : Exception()
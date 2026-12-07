package hr.foi.air.sevenpay.core.model

data class StockShortage(
    val articleId: Int,
    val name: String,
    val requested: Int,
    val available: Int
)
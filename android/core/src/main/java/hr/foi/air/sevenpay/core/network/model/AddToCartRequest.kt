package hr.foi.air.sevenpay.core.network.model

data class AddToCartRequest(
    val articleId: Int,
    val quantity: Int
)

package hr.foi.air.sevenpay.core.network.model

// No amount: the transaction service adds it up from the items.
data class ChargeRequest(
    val pan: String,
    val expiry: String,
    val items: List<ChargeItem>
)

data class ChargeItem(
    val code: String,
    val unitPrice: Long,
    val quantity: Int
)

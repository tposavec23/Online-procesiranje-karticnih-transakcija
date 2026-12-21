package hr.foi.air.sevenpay.core.model

// Total of approved sales in a period, as returned by GET /api/sales/total.
data class SalesTotal(
    // Sum of approved transactions in cents.
    val total: Long,
    val approvedCount: Int,
    val declinedCount: Int
)
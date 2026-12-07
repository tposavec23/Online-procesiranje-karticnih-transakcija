package hr.foi.air.sevenpay.core.model

import com.google.gson.annotations.SerializedName

data class Transaction(
    val id: String,
    val merchantId: Int,
    val amount: Long,
    // Null when the server sends a status this version of the app does not know: Gson then leaves the field null.
    val status: TransactionStatus?,
    // Null when the transaction is not declined, or the server sends a reason this version of the app does not know.
    val declineReason: DeclineReason?,
    val bank: String?,
    val cardLast4: String,
    val createdAt: String,
    val updatedAt: String
)

enum class TransactionStatus {
    @SerializedName("pending")
    PENDING,

    @SerializedName("approved")
    APPROVED,

    @SerializedName("declined")
    DECLINED
}

enum class DeclineReason {
    @SerializedName("issuer_declined")
    ISSUER_DECLINED,

    @SerializedName("bank_unavailable")
    BANK_UNAVAILABLE
}

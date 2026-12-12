package hr.foi.air.sevenpay.core.network.model

import hr.foi.air.sevenpay.core.model.StockShortage

data class ConfirmErrorResponse(
    val error: String?,
    val items: List<StockShortage>?
)
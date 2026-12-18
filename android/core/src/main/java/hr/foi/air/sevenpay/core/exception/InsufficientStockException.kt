package hr.foi.air.sevenpay.core.exception

import hr.foi.air.sevenpay.core.model.StockShortage

class InsufficientStockException(
    val items: List<StockShortage> = emptyList()
) : Exception(
    if (items.isEmpty()) {
        "Not enough stock"
    } else {
        "Not enough stock for ${items.size} article(s)"
    }
)
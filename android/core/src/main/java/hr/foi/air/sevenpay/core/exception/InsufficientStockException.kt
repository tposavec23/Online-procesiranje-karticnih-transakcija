package hr.foi.air.sevenpay.core.exception

import hr.foi.air.sevenpay.core.model.StockShortage

class InsufficientStockException(
    val items: List<StockShortage>
) : Exception("Not enough stock for ${items.size} article(s)")
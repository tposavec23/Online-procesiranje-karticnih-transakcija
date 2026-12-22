package hr.foi.air.sevenpay.core.model

// Prices are in cents.
data class ArticleFilter(
    val categoryId: Int? = null,
    val minPrice: Long? = null,
    val maxPrice: Long? = null,
    val inStock: Boolean? = null
) {
    val hasPriceOrStock: Boolean get() = minPrice != null || maxPrice != null || inStock != null
}

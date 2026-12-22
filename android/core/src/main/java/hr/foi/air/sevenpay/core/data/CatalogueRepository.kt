package hr.foi.air.sevenpay.core.data

import hr.foi.air.sevenpay.core.exception.ArticleNotFoundException
import hr.foi.air.sevenpay.core.model.Article
import hr.foi.air.sevenpay.core.model.ArticleFilter
import hr.foi.air.sevenpay.core.network.CatalogueApi
import retrofit2.HttpException

interface CatalogueRepository {
    suspend fun getArticles(
        limit: Int,
        offset: Int,
        search: String = "",
        filter: ArticleFilter = ArticleFilter()
    ): List<Article>
    suspend fun getArticle(id: Int): Article
}

class NetworkCatalogueRepository(
    private val api: CatalogueApi
) : CatalogueRepository {

    override suspend fun getArticles(
        limit: Int,
        offset: Int,
        search: String,
        filter: ArticleFilter
    ): List<Article> =
        api.getArticles(
            limit = limit,
            offset = offset,
            search = search.ifBlank { null },
            categoryId = filter.categoryId,
            minPrice = filter.minPrice,
            maxPrice = filter.maxPrice,
            inStock = filter.inStock
        )

    override suspend fun getArticle(id: Int): Article {
        try {
            return api.getArticle(id)
        } catch (e: HttpException) {
            if (e.code() == 404) throw ArticleNotFoundException()
            throw e
        }
    }
}
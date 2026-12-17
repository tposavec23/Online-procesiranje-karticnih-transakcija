package hr.foi.air.sevenpay.core.data

import hr.foi.air.sevenpay.core.model.Category
import hr.foi.air.sevenpay.core.network.CategoryApi
import hr.foi.air.sevenpay.core.network.model.CategoryRequest
import hr.foi.air.sevenpay.core.exception.CategoryInUseException
import retrofit2.HttpException

interface CategoryRepository {

    suspend fun getCategories(): List<Category>

    suspend fun getCategory(id: Int): Category

    suspend fun createCategory(
        name: String,
        description: String
    ): Category

    suspend fun updateCategory(
        id: Int,
        name: String,
        description: String
    ): Category

    suspend fun deleteCategory(id: Int)
}

class NetworkCategoryRepository(
    private val api: CategoryApi
) : CategoryRepository {

    override suspend fun getCategories(): List<Category> =
        api.getCategories()

    override suspend fun getCategory(id: Int): Category =
        api.getCategory(id)

    override suspend fun createCategory(
        name: String,
        description: String
    ): Category =
        api.createCategory(CategoryRequest(name, description))

    override suspend fun updateCategory(
        id: Int,
        name: String,
        description: String
    ): Category =
        api.updateCategory(id, CategoryRequest(name, description))

    override suspend fun deleteCategory(id: Int) {
        try {
            api.deleteCategory(id)
        } catch (e: HttpException) {
            if (e.code() == 409) {
                throw CategoryInUseException()
            }
            throw e
        }
    }
}
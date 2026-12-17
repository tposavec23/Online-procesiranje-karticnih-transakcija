package hr.foi.air.sevenpay.core.data

import com.google.gson.Gson
import hr.foi.air.sevenpay.core.exception.CategoryInUseException
import hr.foi.air.sevenpay.core.exception.CategoryNameTakenException
import hr.foi.air.sevenpay.core.exception.CategoryValidationException
import hr.foi.air.sevenpay.core.model.Category
import hr.foi.air.sevenpay.core.network.CategoryApi
import hr.foi.air.sevenpay.core.network.model.ApiFieldError
import hr.foi.air.sevenpay.core.network.model.CategoryRequest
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

    override suspend fun getCategories(): List<Category> {
        return api.getCategories()
    }

    override suspend fun getCategory(id: Int): Category {
        return api.getCategory(id)
    }

    override suspend fun createCategory(
        name: String,
        description: String
    ): Category {
        try {
            return api.createCategory(
                CategoryRequest(
                    name = name,
                    description = description
                )
            )
        } catch (e: HttpException) {
            handleSaveError(e)
        }
    }

    override suspend fun updateCategory(
        id: Int,
        name: String,
        description: String
    ): Category {
        try {
            return api.updateCategory(
                id,
                CategoryRequest(
                    name = name,
                    description = description
                )
            )
        } catch (e: HttpException) {
            handleSaveError(e)
        }
    }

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

    private fun handleSaveError(e: HttpException): Nothing {
        when (e.code()) {
            400 -> {
                val fieldError = runCatching {
                    Gson().fromJson(
                        e.response()?.errorBody()?.string(),
                        ApiFieldError::class.java
                    )
                }.getOrNull()

                throw CategoryValidationException(
                    field = fieldError?.field,
                    code = fieldError?.error
                )
            }

            409 -> throw CategoryNameTakenException()

            else -> throw e
        }
    }
}
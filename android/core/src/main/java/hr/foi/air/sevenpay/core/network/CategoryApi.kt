package hr.foi.air.sevenpay.core.network

import hr.foi.air.sevenpay.core.model.Category
import hr.foi.air.sevenpay.core.network.model.CategoryRequest
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path

interface CategoryApi {

    @GET("api/categories")
    suspend fun getCategories(): List<Category>

    @GET("api/categories/{id}")
    suspend fun getCategory(@Path("id") id: Int): Category

    @POST("api/categories")
    suspend fun createCategory(
        @Body request: CategoryRequest
    ): Category

    @PUT("api/categories/{id}")
    suspend fun updateCategory(
        @Path("id") id: Int,
        @Body request: CategoryRequest
    ): Category

    @DELETE("api/categories/{id}")
    suspend fun deleteCategory(@Path("id") id: Int)
}
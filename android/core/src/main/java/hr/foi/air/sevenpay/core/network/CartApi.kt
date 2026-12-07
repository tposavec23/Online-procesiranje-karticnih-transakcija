package hr.foi.air.sevenpay.core.network

import hr.foi.air.sevenpay.core.model.Cart
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path

data class AddToCartRequest(
    val articleId: Int,
    val quantity: Int
)
data class UpdateQuantityRequest(
    val quantity: Int
)
interface CartApi {
    // The user is recognised by the token that ApiClient adds to every request.
    @POST("api/cart/items")
    suspend fun addItem(@Body request: AddToCartRequest): Cart

    @GET("api/cart")
    suspend fun getCart(): Cart

    @DELETE("api/cart/items/{articleId}")
    suspend fun removeItem(@Path("articleId") articleId: Int): Cart

    @DELETE("api/cart")
    suspend fun clearCart(): Cart

    @PUT("api/cart/items/{articleId}")
    suspend fun updateQuantity(
        @Path("articleId") articleId: Int,
        @Body request: UpdateQuantityRequest
    ): Cart

    @POST("api/cart/confirm")
    suspend fun confirm(): Cart
}
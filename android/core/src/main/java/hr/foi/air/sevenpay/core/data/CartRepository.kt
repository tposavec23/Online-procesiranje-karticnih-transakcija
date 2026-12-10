package hr.foi.air.sevenpay.core.data

import com.google.gson.Gson
import hr.foi.air.sevenpay.core.exception.ArticleNotFoundException
import hr.foi.air.sevenpay.core.exception.ArticleNotInCartException
import hr.foi.air.sevenpay.core.exception.CartEmptyException
import hr.foi.air.sevenpay.core.exception.InsufficientStockException
import hr.foi.air.sevenpay.core.exception.OutOfStockException
import hr.foi.air.sevenpay.core.model.Cart
import hr.foi.air.sevenpay.core.network.CartApi
import hr.foi.air.sevenpay.core.network.model.AddToCartRequest
import hr.foi.air.sevenpay.core.network.model.ConfirmErrorResponse
import hr.foi.air.sevenpay.core.network.model.UpdateQuantityRequest
import retrofit2.HttpException

interface CartRepository {
    suspend fun addToCart(articleId: Int, quantity: Int): Cart
    suspend fun getCart(): Cart
    suspend fun removeFromCart(articleId : Int): Cart
    suspend fun clearCart() : Cart

    suspend fun updateQuantity(articleId: Int, quantity: Int): Cart

    suspend fun confirmCart(): Cart
}

class NetworkCartRepository(
    private val api: CartApi
) : CartRepository {

    override suspend fun addToCart(articleId: Int, quantity: Int): Cart {
        try {
            return api.addItem(AddToCartRequest(articleId, quantity))
        } catch (e: HttpException) {
            when (e.code()) {
                404 -> throw ArticleNotFoundException()
                409 -> throw OutOfStockException()
            }
            throw e
        }
    }
    override suspend fun getCart(): Cart = api.getCart()

    override suspend fun removeFromCart(articleId: Int): Cart {
        try {
            return api.removeItem(articleId)
        } catch (e: HttpException) {
            if (e.code() == 404) throw ArticleNotInCartException()
            throw e
        }
    }
    override suspend fun clearCart(): Cart = api.clearCart()

    override suspend fun updateQuantity(articleId: Int, quantity: Int): Cart {
        try {
            return api.updateQuantity(articleId, UpdateQuantityRequest(quantity))
        } catch (e: HttpException) {
            when (e.code()) {
                404 -> throw ArticleNotInCartException()
                409 -> throw OutOfStockException()
            }
            throw e
        }
    }

    override suspend fun confirmCart(): Cart {
        try {
            return api.confirm()
        } catch (e: HttpException) {
            if (e.code() == 409) {
                val body = e.response()?.errorBody()?.string()
                val error = body?.let {
                    runCatching {
                        Gson().fromJson(it, ConfirmErrorResponse::class.java)
                    }.getOrNull()
                }

                when (error?.error) {
                    "cart_empty" -> throw CartEmptyException()
                    "insufficient_stock" -> throw InsufficientStockException(
                        error.items.orEmpty()
                    )
                }
            }
            throw e
        }
    }
}
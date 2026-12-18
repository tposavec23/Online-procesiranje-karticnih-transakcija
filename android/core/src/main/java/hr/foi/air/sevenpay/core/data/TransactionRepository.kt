package hr.foi.air.sevenpay.core.data

import hr.foi.air.sevenpay.core.exception.InvalidChargeException
import hr.foi.air.sevenpay.core.exception.InsufficientStockException
import hr.foi.air.sevenpay.core.model.Card
import hr.foi.air.sevenpay.core.model.CartItem
import hr.foi.air.sevenpay.core.model.Transaction
import hr.foi.air.sevenpay.core.network.TransactionApi
import hr.foi.air.sevenpay.core.network.model.ChargeItem
import hr.foi.air.sevenpay.core.network.model.ChargeRequest
import retrofit2.HttpException

interface TransactionRepository {
    // The same idempotencyKey never charges twice.
    // InvalidChargeException and InsufficientStockException
    // mean the request was refused and nothing was charged.
    suspend fun charge(
        idempotencyKey: String,
        card: Card,
        items: List<CartItem>
    ): Transaction
}

class NetworkTransactionRepository(
    private val api: TransactionApi
) : TransactionRepository {

    override suspend fun charge(
        idempotencyKey: String,
        card: Card,
        items: List<CartItem>
    ): Transaction {
        val request = ChargeRequest(
            pan = card.number,
            expiry = card.expiry,
            items = items.map {
                ChargeItem(
                    code = it.code,
                    unitPrice = it.unitPrice,
                    quantity = it.quantity
                )
            }
        )

        try {
            return api.charge(idempotencyKey, request)
        } catch (e: HttpException) {
            when (e.code()) {
                400, 401, 403 -> throw InvalidChargeException()
                409 -> throw InsufficientStockException()
            }
            throw e
        }
    }
}
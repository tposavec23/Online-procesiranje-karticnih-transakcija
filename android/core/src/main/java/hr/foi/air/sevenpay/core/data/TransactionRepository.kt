package hr.foi.air.sevenpay.core.data

import hr.foi.air.sevenpay.core.exception.InvalidChargeException
import hr.foi.air.sevenpay.core.model.Card
import hr.foi.air.sevenpay.core.model.CartItem
import hr.foi.air.sevenpay.core.model.Transaction
import hr.foi.air.sevenpay.core.network.TransactionApi
import hr.foi.air.sevenpay.core.network.model.ChargeItem
import hr.foi.air.sevenpay.core.network.model.ChargeRequest
import retrofit2.HttpException
import hr.foi.air.sevenpay.core.model.SalesTotal
import java.time.Instant

interface TransactionRepository {
    // The same idempotencyKey never charges twice. InvalidChargeException means the request was refused
    // and nothing was charged (400, 401, 403).
    suspend fun charge(idempotencyKey: String, card: Card, items: List<CartItem>): Transaction
    // Total of approved sales in [from, to): "from" is included, "to" is not.
    suspend fun salesTotal(from: Instant, to: Instant): SalesTotal
    // All transactions of the store, the newest first.
    suspend fun transactions(): List<Transaction>
    // One transaction with all of its stored fields.
    suspend fun transaction(id: String): Transaction
}

class NetworkTransactionRepository(
    private val api: TransactionApi
) : TransactionRepository {

    override suspend fun charge(idempotencyKey: String, card: Card, items: List<CartItem>): Transaction {
        val request = ChargeRequest(
            pan = card.number,
            expiry = card.expiry,
            items = items.map { ChargeItem(code = it.code, unitPrice = it.unitPrice, quantity = it.quantity) }
        )
        try {
            return api.charge(idempotencyKey, request)
        } catch (e: HttpException) {
            when (e.code()) {
                400, 401, 403 -> throw InvalidChargeException()
            }
            throw e
        }
    }

    override suspend fun salesTotal(from: Instant, to: Instant): SalesTotal =
        api.salesTotal(from.toString(), to.toString())

    override suspend fun transactions(): List<Transaction> = api.transactions()
    override suspend fun transaction(id: String): Transaction = api.transaction(id)
}

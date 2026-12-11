package hr.foi.air.sevenpay.core.network

import hr.foi.air.sevenpay.core.model.Transaction
import hr.foi.air.sevenpay.core.network.model.ChargeRequest
import retrofit2.http.Body
import retrofit2.http.Header
import retrofit2.http.POST

interface TransactionApi {
    @POST("api/transactions")
    suspend fun charge(
        @Header("Idempotency-Key") idempotencyKey: String,
        @Body request: ChargeRequest
    ): Transaction
}

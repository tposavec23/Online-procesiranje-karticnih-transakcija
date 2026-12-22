package hr.foi.air.sevenpay.core.network

import hr.foi.air.sevenpay.core.model.SalesTotal
import hr.foi.air.sevenpay.core.model.Transaction
import hr.foi.air.sevenpay.core.network.model.ChargeRequest
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.Header
import retrofit2.http.POST
import retrofit2.http.Path
import retrofit2.http.Query

interface TransactionApi {
    @POST("api/transactions")
    suspend fun charge(
        @Header("Idempotency-Key") idempotencyKey: String,
        @Body request: ChargeRequest
    ): Transaction
    // All transactions of the store, the newest first.
    @GET("api/transactions")
    suspend fun transactions(): List<Transaction>
    @GET("api/transactions/{id}")
    suspend fun transaction(@Path("id") id: String): Transaction
    @GET("api/sales/total")
    suspend fun salesTotal(
        // RFC 3339 times in UTC, e.g. 2026-12-01T00:00:00Z; "to" is exclusive.
        @Query("from") from: String,
        @Query("to") to: String
    ): SalesTotal
}
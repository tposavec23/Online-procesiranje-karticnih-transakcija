package hr.foi.air.sevenpay.core.network

import hr.foi.air.sevenpay.core.BuildConfig
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory
import java.util.concurrent.TimeUnit

class ApiClient(
    private val sessionManager: SessionManager
) {

    private val okHttpClient = OkHttpClient.Builder()
        .addInterceptor { chain ->
            val token = sessionManager.token
            val request = if (token != null) {
                chain.request().newBuilder()
                    .header("Authorization", "Bearer $token")
                    .build()
            } else {
                chain.request()
            }
            val response = chain.proceed(request)
            if (response.code() == 401 && token != null) {
                sessionManager.expire()
            }
            response
        }
        .build()

    // A charge takes up to 15 s on the server, longer than OkHttp's default 10 s read timeout.
    private val chargeClient = okHttpClient.newBuilder()
        .readTimeout(20, TimeUnit.SECONDS)
        .build()

    private fun retrofit(baseUrl: String, client: OkHttpClient = okHttpClient): Retrofit =
        Retrofit.Builder()
            .baseUrl(baseUrl)
            .client(client)
            .addConverterFactory(GsonConverterFactory.create())
            .build()

    val catalogueApi: CatalogueApi by lazy { retrofit(BuildConfig.CATALOGUE_BASE_URL).create(CatalogueApi::class.java) }
    val accountApi: AccountApi by lazy { retrofit(BuildConfig.ACCOUNT_BASE_URL).create(AccountApi::class.java) }

    val cartApi: CartApi by lazy { retrofit(BuildConfig.CATALOGUE_BASE_URL).create(CartApi::class.java) }
    val categoryApi: CategoryApi by lazy {
        retrofit(BuildConfig.CATALOGUE_BASE_URL)
            .create(CategoryApi::class.java)
    }
    val transactionApi: TransactionApi by lazy {
        retrofit(BuildConfig.TRANSACTION_BASE_URL, chargeClient).create(TransactionApi::class.java)
    }
}

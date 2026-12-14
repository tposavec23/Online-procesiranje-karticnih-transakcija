package hr.foi.air.sevenpay

import hr.foi.air.sevenpay.cardinput.CardInput
import hr.foi.air.sevenpay.core.data.AccountRepository
import hr.foi.air.sevenpay.core.data.CartRepository
import hr.foi.air.sevenpay.core.data.CatalogueRepository
import hr.foi.air.sevenpay.core.data.NetworkAccountRepository
import hr.foi.air.sevenpay.core.data.NetworkCartRepository
import hr.foi.air.sevenpay.core.data.NetworkCatalogueRepository
import hr.foi.air.sevenpay.core.data.NetworkTransactionRepository
import hr.foi.air.sevenpay.core.data.TransactionRepository
import hr.foi.air.sevenpay.core.network.SessionManager
import hr.foi.air.sevenpay.core.network.ApiClient
import java.util.ServiceLoader
import hr.foi.air.sevenpay.core.data.CategoryRepository
import hr.foi.air.sevenpay.core.data.NetworkCategoryRepository

class AppContainer {
    private val sessionManager = SessionManager()
    private val apiClient = ApiClient(sessionManager)

    val accountRepository: AccountRepository by lazy { NetworkAccountRepository(apiClient.accountApi, sessionManager) }
    val cartRepository: CartRepository by lazy { NetworkCartRepository(apiClient.cartApi) }
    val catalogueRepository: CatalogueRepository by lazy { NetworkCatalogueRepository(apiClient.catalogueApi) }

    val categoryRepository: CategoryRepository by lazy {
        NetworkCategoryRepository(apiClient.categoryApi)
    }

    val transactionRepository: TransactionRepository by lazy { NetworkTransactionRepository(apiClient.transactionApi) }

    // Found through META-INF/services of each way of entering a card, sorted so the buttons keep their order.
    val cardInputs: List<CardInput> by lazy {
        ServiceLoader.load(CardInput::class.java, CardInput::class.java.classLoader).sortedBy { it.name }
    }
}
package hr.foi.air.sevenpay.core.data

import hr.foi.air.sevenpay.core.exception.InvalidCredentialsException
import hr.foi.air.sevenpay.core.model.User
import hr.foi.air.sevenpay.core.network.AccountApi
import hr.foi.air.sevenpay.core.network.CreateUserRequest
import hr.foi.air.sevenpay.core.network.LoginRequest
import hr.foi.air.sevenpay.core.network.SessionManager
import retrofit2.HttpException

interface AccountRepository {
    suspend fun login(username: String, password: String): User
    suspend fun getUsers(): List<User>
    suspend fun createUser(request: CreateUserRequest): User
}

class NetworkAccountRepository(
    private val api: AccountApi,
    private val sessionManager: SessionManager
) : AccountRepository {

    override suspend fun login(username: String, password: String): User {
        try {
            val response = api.login(LoginRequest(username.trim(), password))
            sessionManager.saveToken(response.token)
            return response.user
        } catch (e: HttpException) {
            if (e.code() == 401) throw InvalidCredentialsException()
            throw e
        }
    }
    override suspend fun getUsers(): List<User> = api.getUsers()
    override suspend fun createUser(request: CreateUserRequest): User = api.createUser(request)
}
package hr.foi.air.sevenpay.core.data

import com.google.gson.Gson
import hr.foi.air.sevenpay.core.exception.CreateUserException
import hr.foi.air.sevenpay.core.exception.InvalidCredentialsException
import hr.foi.air.sevenpay.core.model.Role
import hr.foi.air.sevenpay.core.model.User
import hr.foi.air.sevenpay.core.network.AccountApi
import hr.foi.air.sevenpay.core.network.SessionManager
import hr.foi.air.sevenpay.core.network.model.ApiFieldError
import hr.foi.air.sevenpay.core.network.model.CreateUserRequest
import hr.foi.air.sevenpay.core.network.model.LoginRequest
import retrofit2.HttpException
import hr.foi.air.sevenpay.core.exception.OwnRoleChangeException
import hr.foi.air.sevenpay.core.exception.RoleChangeForbiddenException
import hr.foi.air.sevenpay.core.exception.UpdateUserException
import hr.foi.air.sevenpay.core.exception.UserNotFoundException
import hr.foi.air.sevenpay.core.network.model.UpdateRoleRequest
import hr.foi.air.sevenpay.core.network.model.UpdateUserRequest

interface AccountRepository {
    suspend fun login(username: String, password: String): User
    suspend fun getUsers(): List<User>
    suspend fun createUser(
        firstName: String,
        lastName: String,
        username: String,
        password: String,
        role: Role
    ): User

    suspend fun updateRole(id: Int, role: Role): User

    suspend fun updateUser(
        id: Int,
        firstName: String,
        lastName: String,
        username: String,
        newPassword: String?
    ): User

    fun logout()
    var onSessionExpired: (() -> Unit)?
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

    override suspend fun createUser(
        firstName: String,
        lastName: String,
        username: String,
        password: String,
        role: Role
    ): User {
        try {
            return api.createUser(
                CreateUserRequest(
                    firstName = firstName,
                    lastName = lastName,
                    username = username,
                    password = password,
                    role = role
                )
            )
        } catch (e: HttpException) {
            if (e.code() == 400 || e.code() == 409) {
                val apiError = parseFieldError(e)
                throw CreateUserException(apiError?.field, apiError?.error ?: "unknown")
            }
            throw e
        }
    }

    override suspend fun updateRole(id: Int, role: Role): User {
        try {
            return api.updateRole(id, UpdateRoleRequest(role))
        } catch (e: HttpException) {
            when (e.code()) {
                403 -> throw RoleChangeForbiddenException()
                404 -> throw UserNotFoundException()
                409 -> throw OwnRoleChangeException()
            }
            throw e
        }
    }

    override suspend fun updateUser(
        id: Int,
        firstName: String,
        lastName: String,
        username: String,
        newPassword: String?
    ): User {
        try {
            return api.updateUser(
                id,
                UpdateUserRequest(
                    firstName = firstName,
                    lastName = lastName,
                    username = username,
                    password = newPassword
                )
            )
        } catch (e: HttpException) {
            when (e.code()) {
                400, 409 -> {
                    val apiError = parseFieldError(e)
                    throw UpdateUserException(apiError?.field, apiError?.error ?: "unknown")
                }
                404 -> throw UserNotFoundException()
            }
            throw e
        }
    }

    private fun parseFieldError(e: HttpException): ApiFieldError? {
        val body = e.response()?.errorBody()?.string() ?: return null
        return runCatching { Gson().fromJson(body, ApiFieldError::class.java) }.getOrNull()
    }

    override fun logout() {
        sessionManager.clear()
    }

    override var onSessionExpired: (() -> Unit)?
        get() = sessionManager.onSessionExpired
        set(value) {
            sessionManager.onSessionExpired = value
        }
}
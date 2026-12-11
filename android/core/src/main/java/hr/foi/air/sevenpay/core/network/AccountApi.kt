package hr.foi.air.sevenpay.core.network
import hr.foi.air.sevenpay.core.model.User
import hr.foi.air.sevenpay.core.network.model.CreateUserRequest
import hr.foi.air.sevenpay.core.network.model.LoginRequest
import hr.foi.air.sevenpay.core.network.model.LoginResponse
import hr.foi.air.sevenpay.core.network.model.UpdateRoleRequest
import hr.foi.air.sevenpay.core.network.model.UpdateUserRequest
import retrofit2.http.GET

import retrofit2.http.Body
import retrofit2.http.PATCH
import retrofit2.http.POST
import retrofit2.http.Path

interface AccountApi {
    @POST("api/auth/login")
    suspend fun login(@Body request: LoginRequest): LoginResponse
    @GET("api/users")
    suspend fun getUsers(): List<User>

    @POST("api/users")
    suspend fun createUser(@Body request: CreateUserRequest): User

    @PATCH("api/users/{id}/role")
    suspend fun updateRole(
        @Path("id") id: Int,
        @Body request: UpdateRoleRequest
    ): User

    @PATCH("api/users/{id}")
    suspend fun updateUser(
        @Path("id") id: Int,
        @Body request: UpdateUserRequest
    ): User
}
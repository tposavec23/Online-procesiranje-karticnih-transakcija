package hr.foi.air.sevenpay.core.network

import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow

class SessionManager {

    @Volatile
    var token: String? = null
        private set

    // Emits once each time the session expires; any number of listeners can collect it.
    private val _sessionExpired = MutableSharedFlow<Unit>(extraBufferCapacity = 1)
    val sessionExpired: SharedFlow<Unit> = _sessionExpired.asSharedFlow()

    fun saveToken(token: String) {
        this.token = token
    }

    fun clear() {
        token = null
    }

    fun expire() {
        token = null
        _sessionExpired.tryEmit(Unit)
    }
}
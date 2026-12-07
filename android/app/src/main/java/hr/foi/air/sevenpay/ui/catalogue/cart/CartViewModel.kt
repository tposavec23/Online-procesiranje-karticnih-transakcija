package hr.foi.air.sevenpay.ui.catalogue.cart

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.ViewModelProvider.AndroidViewModelFactory.Companion.APPLICATION_KEY
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import hr.foi.air.sevenpay.SevenPayApplication
import hr.foi.air.sevenpay.core.data.CartRepository
import hr.foi.air.sevenpay.core.exception.ArticleNotFoundException
import hr.foi.air.sevenpay.core.exception.ArticleNotInCartException
import hr.foi.air.sevenpay.core.exception.OutOfStockException
import hr.foi.air.sevenpay.core.model.Article
import hr.foi.air.sevenpay.core.model.CartItem
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.launch
import hr.foi.air.sevenpay.core.exception.CartEmptyException
import hr.foi.air.sevenpay.core.exception.InsufficientStockException
import hr.foi.air.sevenpay.core.model.Cart
import hr.foi.air.sevenpay.core.model.StockShortage

class CartViewModel(
    private val cartRepository: CartRepository
) : ViewModel() {

    private val _state = MutableStateFlow<CartUiState>(CartUiState.Loading)
    val state: StateFlow<CartUiState> = _state.asStateFlow()

    private val _messages = Channel<String>(Channel.BUFFERED)
    val messages: Flow<String> = _messages.receiveAsFlow()

    private val _isConfirming = MutableStateFlow(false)
    val isConfirming: StateFlow<Boolean> = _isConfirming.asStateFlow()

    private val _stockShortages = MutableStateFlow<List<StockShortage>>(emptyList())
    val stockShortages: StateFlow<List<StockShortage>> = _stockShortages.asStateFlow()

    private val _confirmedCart = MutableStateFlow<Cart?>(null)
    val confirmedCart: StateFlow<Cart?> = _confirmedCart.asStateFlow()

    private var isAdding = false
    private var isRemoving = false
    private var isClearing = false

    private var isUpdating = false

    init {
        loadCart()
    }

    fun loadCart() {
        viewModelScope.launch {
            _state.value = CartUiState.Loading
            _state.value = try {
                CartUiState.Success(cartRepository.getCart())
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                CartUiState.Error("Dohvat košarice i ukupne cijene nije uspio. Provjerite vezu i pokušajte ponovno.")
            }
        }
    }

    fun addToCart(article: Article, quantity: Int) {

        if (isAdding) return
        isAdding = true

        if (isAdding || _isConfirming.value) return

        viewModelScope.launch {
            val message = try {
                // The server returns the updated cart, so the cart screen is refreshed without another request.
                val cart = cartRepository.addToCart(article.id, quantity)
                _state.value = CartUiState.Success(cart)
                if (quantity > 1) {
                    "Dodano u košaricu: ${article.name} × $quantity"
                } else {
                    "Dodano u košaricu: ${article.name}"
                }
            } catch (e: ArticleNotFoundException) {
                "Artikl više ne postoji."
            } catch (e: OutOfStockException) {
                "Nema dovoljno artikala na zalihi."
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                "Dodavanje u košaricu nije uspjelo. Provjerite vezu i pokušajte ponovno."
            } finally {
                isAdding = false
            }
            _messages.send(message)
        }
    }

    fun removeFromCart(item: CartItem) {
        if (isRemoving) return
        isRemoving = true

        if (isRemoving || _isConfirming.value) return

        viewModelScope.launch {
            val message = try {
                // The server returns the updated cart with the new total price.
                val cart = cartRepository.removeFromCart(item.articleId)
                _state.value = CartUiState.Success(cart)
                "Uklonjeno iz košarice: ${item.name}"
            } catch (e: ArticleNotInCartException) {
                // The item is already gone on the server, so show the real cart.
                loadCart()
                "Artikl više nije u košarici."
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                "Uklanjanje artikla nije uspjelo. Provjerite vezu i pokušajte ponovno."
            } finally {
                isRemoving = false
            }
            _messages.send(message)
        }
    }

    fun clearCart() {

        if (isClearing) return
        isClearing = true

        if (isClearing || _isConfirming.value) return

        viewModelScope.launch {
            val message = try {
                // The server returns the empty cart with the total price reset to zero.
                val cart = cartRepository.clearCart()
                _state.value = CartUiState.Success(cart)
                "Košarica je ispražnjena."
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                // The cart state is left as it was, so nothing disappears from the screen.
                "Pražnjenje košarice nije uspjelo. Provjerite vezu i pokušajte ponovno."
            } finally {
                isClearing = false
            }
            _messages.send(message)
        }
    }

    fun changeQuantity(item: CartItem, quantity: Int) {

        if (quantity < 1 || isUpdating) return
        isUpdating = true

        if (quantity < 1 || isUpdating || _isConfirming.value) return

        viewModelScope.launch {
            val message = try {
                // The server returns the updated cart with recalculated totals.
                val cart = cartRepository.updateQuantity(item.articleId, quantity)
                _state.value = CartUiState.Success(cart)
                null
            } catch (e: ArticleNotInCartException) {
                // The item is already gone on the server, so show the real cart.
                loadCart()
                "Artikl više nije u košarici."
            } catch (e: OutOfStockException) {
                "Nema dovoljno artikala na zalihi."
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                "Promjena količine nije uspjela. Provjerite vezu i pokušajte ponovno."
            } finally {
                isUpdating = false
            }
            message?.let { _messages.send(it) }
        }
    }

    fun confirmCart(onConfirmed: () -> Unit) {
        if (_isConfirming.value || isAdding || isRemoving ||
            isClearing || isUpdating
        ) return

        val currentState = _state.value
        if (currentState !is CartUiState.Success ||
            currentState.cart.items.isEmpty()
        ) return

        _isConfirming.value = true
        _stockShortages.value = emptyList()

        viewModelScope.launch {
            try {
                val cart = cartRepository.confirmCart()

                _state.value = CartUiState.Success(cart)
                _confirmedCart.value = cart

                onConfirmed()

            } catch (e: CartEmptyException) {
                loadCart()
                _messages.send("Košarica je prazna.")

            } catch (e: InsufficientStockException) {
                _stockShortages.value = e.items

            } catch (e: CancellationException) {
                throw e

            } catch (e: Exception) {
                _messages.send(
                    "Prelazak na naplatu nije uspio. Provjerite vezu i pokušajte ponovno."
                )

            } finally {
                _isConfirming.value = false
            }
        }
    }
    fun dismissStockShortages() {
        _stockShortages.value = emptyList()
    }

    fun resetConfirmation() {
        _confirmedCart.value = null
        _stockShortages.value = emptyList()
    }
    companion object {
        val Factory: ViewModelProvider.Factory = viewModelFactory {
            initializer {
                val application = this[APPLICATION_KEY] as SevenPayApplication
                CartViewModel(application.container.cartRepository)
            }
        }
    }
}
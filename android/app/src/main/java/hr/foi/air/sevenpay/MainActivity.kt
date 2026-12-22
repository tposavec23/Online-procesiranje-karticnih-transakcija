package hr.foi.air.sevenpay

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.BackHandler
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import hr.foi.air.sevenpay.core.model.Article
import hr.foi.air.sevenpay.core.model.Role
import hr.foi.air.sevenpay.core.model.User
import hr.foi.air.sevenpay.navigation.AdminBottomNavigationBar
import hr.foi.air.sevenpay.navigation.AdminTab
import hr.foi.air.sevenpay.navigation.BottomNavigationBar
import hr.foi.air.sevenpay.navigation.MerchantTab
import hr.foi.air.sevenpay.ui.account.AccountScreen
import hr.foi.air.sevenpay.ui.admin.categories.CategoryViewModel
import hr.foi.air.sevenpay.ui.admin.users.CreateUserScreen
import hr.foi.air.sevenpay.ui.admin.users.CreateUserViewModel
import hr.foi.air.sevenpay.ui.admin.users.EditUserScreen
import hr.foi.air.sevenpay.ui.admin.users.EditUserViewModel
import hr.foi.air.sevenpay.ui.admin.users.UserListScreen
import hr.foi.air.sevenpay.ui.admin.users.UserListViewModel
import hr.foi.air.sevenpay.ui.catalogue.cart.CartScreen
import hr.foi.air.sevenpay.ui.catalogue.cart.CartViewModel
import hr.foi.air.sevenpay.ui.catalogue.detail.ArticleDetailRoute
import hr.foi.air.sevenpay.ui.catalogue.list.CatalogueScreen
import hr.foi.air.sevenpay.ui.catalogue.list.CatalogueViewModel
import hr.foi.air.sevenpay.ui.categories.CategoryScreen
import hr.foi.air.sevenpay.ui.login.LoginScreen
import hr.foi.air.sevenpay.ui.login.LoginViewModel
import hr.foi.air.sevenpay.ui.payment.PaymentRoute
import hr.foi.air.sevenpay.ui.sales.SalesTotalRoute
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import java.util.UUID
import hr.foi.air.sevenpay.ui.transactions.list.TransactionListRoute
import hr.foi.air.sevenpay.ui.transactions.detail.TransactionDetailsRoute

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        setContent {
            SevenPayTheme {
                val loginViewModel: LoginViewModel =
                    viewModel(factory = LoginViewModel.Factory)

                val loginState by loginViewModel.state.collectAsStateWithLifecycle()
                val user = loginState.loggedInUser

                if (user == null) {
                    LoginScreen(
                        state = loginState,
                        onUsernameChange = loginViewModel::onUsernameChange,
                        onPasswordChange = loginViewModel::onPasswordChange,
                        onLoginClick = loginViewModel::login,
                        onInfoMessageShown = loginViewModel::onInfoMessageShown
                    )
                } else {
                    when (user.role) {
                        Role.MERCHANT -> MerchantHome(
                            user = user,
                            onLogout = loginViewModel::logout
                        )

                        Role.ADMIN -> AdminHome(
                            user = user,
                            onLogout = loginViewModel::logout
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun MerchantHome(user: User, onLogout: () -> Unit) {
    var selectedTab by rememberSaveable {
        mutableStateOf(MerchantTab.ARTICLES)
    }

    var selectedArticleId by rememberSaveable {
        mutableStateOf<Int?>(null)
    }
    var showSalesTotal by rememberSaveable {
        mutableStateOf(false)
    }
    var selectedTransactionId by rememberSaveable {
        mutableStateOf<String?>(null)
    }
    // One id per payment, so every payment gets its own PaymentViewModel.
    var checkoutId by rememberSaveable {
        mutableStateOf<String?>(null)
    }

    val cartViewModel: CartViewModel = viewModel(
        key = "cart-${user.id}",
        factory = CartViewModel.Factory
    )

    val catalogueViewModel: CatalogueViewModel = viewModel(
        key = "merchant-catalogue-${user.id}",
        factory = CatalogueViewModel.Factory
    )

    val cartState by cartViewModel.state.collectAsStateWithLifecycle()

    val isConfirming by cartViewModel.isConfirming.collectAsStateWithLifecycle()

    val stockShortages by cartViewModel.stockShortages.collectAsStateWithLifecycle()

    val confirmedCart by cartViewModel.confirmedCart.collectAsStateWithLifecycle()

    val checkoutCart = confirmedCart?.takeIf {
        checkoutId != null && it.items.isNotEmpty()
    }

    val showsPayment =
        selectedTab == MerchantTab.CART && checkoutCart != null

    val finishCheckout = {
        checkoutId = null
        cartViewModel.resetConfirmation()
        cartViewModel.loadCart()
    }

    val addToCart = { article: Article, quantity: Int ->
        checkoutId = null
        cartViewModel.resetConfirmation()
        cartViewModel.addToCart(article, quantity)
    }

    val snackbarHostState = remember { SnackbarHostState() }

    LaunchedEffect(cartViewModel) {
        cartViewModel.messages.collect { message ->
            withTimeoutOrNull(2000L) {
                snackbarHostState.showSnackbar(message)
            }
        }
    }

    Scaffold(
        modifier = Modifier.fillMaxSize(),
        snackbarHost = {
            SnackbarHost(snackbarHostState)
        },
        bottomBar = {
            // Hidden during the payment, so the cart cannot change while it is charged.
            if (!showsPayment) {
                BottomNavigationBar(
                    selectedTab = selectedTab,
                    onTabSelected = {
                        if (!isConfirming) {
                            selectedTab = it
                            selectedArticleId = null
                            showSalesTotal = false
                            selectedTransactionId = null
                        }
                    }
                )
            }
        }
    ) { innerPadding ->
        Box(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding)
        ) {
            when (selectedTab) {
                MerchantTab.ARTICLES -> {
                    val articleId = selectedArticleId

                    if (articleId != null) {
                        BackHandler {
                            selectedArticleId = null
                        }

                        ArticleDetailRoute(
                            articleId = articleId,
                            onBack = {
                                selectedArticleId = null
                            },
                            onAddToCart = addToCart
                        )
                    } else {
                        LaunchedEffect(catalogueViewModel) {
                            catalogueViewModel.refreshCatalogue()
                        }

                        val state by catalogueViewModel.state.collectAsStateWithLifecycle()

                        val categoriesState by catalogueViewModel.categoriesState
                            .collectAsStateWithLifecycle()

                        val filter by catalogueViewModel.filter.collectAsStateWithLifecycle()

                        CatalogueScreen(
                            state = state,
                            onArticleClick = { article ->
                                selectedArticleId = article.id
                            },
                            onRetry = {
                                catalogueViewModel.loadArticles()
                            },
                            onLoadMore = {
                                catalogueViewModel.loadMore()
                            },
                            onAddToCart = { article ->
                                addToCart(article, 1)
                            },
                            initialQuery = catalogueViewModel.currentQuery,
                            onQueryChange = catalogueViewModel::onQueryChange,
                            onClearQuery = catalogueViewModel::clearQuery,
                            categoriesState = categoriesState,
                            onCategorySelected = catalogueViewModel::onCategorySelected,
                            onRetryCategories = catalogueViewModel::loadCategories,
                            filter = filter,
                            onApplyFilter = catalogueViewModel::applyFilter,
                            onClearFilter = catalogueViewModel::clearFilter
                        )
                    }
                }

                MerchantTab.CART -> {
                    val id = checkoutId

                    if (id != null && checkoutCart != null) {
                        PaymentRoute(
                            checkoutId = id,
                            cart = checkoutCart,
                            onBack = finishCheckout,
                            onNewSale = {
                                finishCheckout()
                                selectedArticleId = null
                                selectedTab = MerchantTab.ARTICLES
                            }
                        )
                    } else {
                        CartScreen(
                            state = cartState,
                            onRetry = cartViewModel::loadCart,
                            onCheckout = {
                                cartViewModel.confirmCart {
                                    checkoutId = UUID.randomUUID().toString()
                                }
                            },
                            onRemoveItem = cartViewModel::removeFromCart,
                            onClearCart = cartViewModel::clearCart,
                            onChangeQuantity = cartViewModel::changeQuantity,
                            isConfirming = isConfirming,
                            stockShortages = stockShortages,
                            onDismissStockShortages = cartViewModel::dismissStockShortages
                        )
                    }
                }

                MerchantTab.ACCOUNT -> AccountScreen(
                    user = user,
                    onLogoutClick = onLogout
                )


                MerchantTab.TRANSACTIONS -> {
                    val transactionId = selectedTransactionId

                    if (showSalesTotal) {
                        BackHandler {
                            showSalesTotal = false
                        }

                        SalesTotalRoute(onBack = { showSalesTotal = false })
                    } else if (transactionId != null) {
                        BackHandler {
                            selectedTransactionId = null
                        }

                        TransactionDetailsRoute(
                            transactionId = transactionId,
                            onBack = { selectedTransactionId = null }
                        )
                    } else {
                        TransactionListRoute(
                            onSalesTotalClick = { showSalesTotal = true },
                            onTransactionClick = { selectedTransactionId = it },
                            onBrowseArticlesClick = { selectedTab = MerchantTab.ARTICLES }
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun AdminHome(user: User, onLogout: () -> Unit) {
    var selectedTab by rememberSaveable {
        mutableStateOf(AdminTab.USERS)
    }

    var showCreateUser by rememberSaveable {
        mutableStateOf(false)
    }

    var selectedUserId by rememberSaveable {
        mutableStateOf<Int?>(null)
    }

    var selectedArticleId by rememberSaveable {
        mutableStateOf<Int?>(null)
    }

    val snackbarHostState = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()

    Scaffold(
        modifier = Modifier.fillMaxSize(),
        snackbarHost = {
            SnackbarHost(snackbarHostState)
        },
        bottomBar = {
            AdminBottomNavigationBar(
                selectedTab = selectedTab,
                onTabSelected = {
                    selectedTab = it
                    selectedArticleId = null
                }
            )
        }
    ) { innerPadding ->
        Box(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding)
        ) {
            when (selectedTab) {
                AdminTab.USERS -> {
                    val userListViewModel: UserListViewModel =
                        viewModel(factory = UserListViewModel.Factory)

                    val createUserViewModel: CreateUserViewModel =
                        viewModel(factory = CreateUserViewModel.Factory)

                    val editUserViewModel: EditUserViewModel =
                        viewModel(factory = EditUserViewModel.Factory)

                    val editState by editUserViewModel.state.collectAsStateWithLifecycle()

                    if (showCreateUser) {
                        val createState by createUserViewModel.state.collectAsStateWithLifecycle()

                        BackHandler {
                            showCreateUser = false
                        }

                        LaunchedEffect(createState.isCreated) {
                            if (createState.isCreated) {
                                showCreateUser = false
                                userListViewModel.loadUsers()

                                scope.launch {
                                    snackbarHostState.showSnackbar(
                                        "Korisnički račun je kreiran."
                                    )
                                }
                            }
                        }

                        CreateUserScreen(
                            state = createState,
                            onFirstNameChange = createUserViewModel::onFirstNameChange,
                            onLastNameChange = createUserViewModel::onLastNameChange,
                            onUsernameChange = createUserViewModel::onUsernameChange,
                            onPasswordChange = createUserViewModel::onPasswordChange,
                            onRoleChange = createUserViewModel::onRoleChange,
                            onSubmit = createUserViewModel::submit,
                            onBack = {
                                showCreateUser = false
                            }
                        )
                    } else if (selectedUserId != null && editState.user != null) {
                        BackHandler(enabled = !editState.isSaving) {
                            selectedUserId = null
                        }

                        LaunchedEffect(editState.isSaved) {
                            if (editState.isSaved) {
                                selectedUserId = null
                                userListViewModel.loadUsers()

                                scope.launch {
                                    snackbarHostState.showSnackbar(
                                        "Promjene su spremljene."
                                    )
                                }
                            }
                        }

                        EditUserScreen(
                            state = editState,
                            isOwnAccount = editState.user?.id == user.id,
                            onFirstNameChange = editUserViewModel::onFirstNameChange,
                            onLastNameChange = editUserViewModel::onLastNameChange,
                            onUsernameChange = editUserViewModel::onUsernameChange,
                            onPasswordChange = editUserViewModel::onPasswordChange,
                            onRoleChange = editUserViewModel::onRoleChange,
                            onSave = editUserViewModel::save,
                            onBack = {
                                selectedUserId = null
                            }
                        )
                    } else {
                        val state by userListViewModel.state.collectAsStateWithLifecycle()

                        UserListScreen(
                            state = state,
                            onRetry = userListViewModel::loadUsers,
                            onCreateUserClick = {
                                createUserViewModel.reset()
                                showCreateUser = true
                            },
                            onUserClick = { clickedUser ->
                                editUserViewModel.open(clickedUser)
                                selectedUserId = clickedUser.id
                            }
                        )
                    }
                }

                AdminTab.ACCOUNT -> AccountScreen(
                    user = user,
                    onLogoutClick = onLogout
                )

                AdminTab.ARTICLES -> {
                    val articleId = selectedArticleId

                    if (articleId != null) {
                        BackHandler {
                            selectedArticleId = null
                        }

                        ArticleDetailRoute(
                            articleId = articleId,
                            onBack = {
                                selectedArticleId = null
                            },
                            showAddToCart = false
                        )
                    } else {
                        val catalogueViewModel: CatalogueViewModel =
                            viewModel(
                                key = "admin-catalogue-${user.id}",
                                factory = CatalogueViewModel.Factory
                            )

                        LaunchedEffect(catalogueViewModel) {
                            catalogueViewModel.refreshCatalogue()
                        }

                        val state by catalogueViewModel.state.collectAsStateWithLifecycle()

                        val categoriesState by catalogueViewModel.categoriesState
                            .collectAsStateWithLifecycle()

                        val filter by catalogueViewModel.filter.collectAsStateWithLifecycle()

                        CatalogueScreen(
                            state = state,
                            onArticleClick = { article ->
                                selectedArticleId = article.id
                            },
                            onRetry = {
                                catalogueViewModel.loadArticles()
                            },
                            onLoadMore = {
                                catalogueViewModel.loadMore()
                            },
                            initialQuery = catalogueViewModel.currentQuery,
                            onQueryChange = catalogueViewModel::onQueryChange,
                            onClearQuery = catalogueViewModel::clearQuery,
                            showAddToCart = false,
                            categoriesState = categoriesState,
                            onCategorySelected = catalogueViewModel::onCategorySelected,
                            onRetryCategories = catalogueViewModel::loadCategories,
                            filter = filter,
                            onApplyFilter = catalogueViewModel::applyFilter,
                            onClearFilter = catalogueViewModel::clearFilter
                        )
                    }
                }

                AdminTab.CATEGORIES -> {
                    val categoryViewModel: CategoryViewModel = viewModel(
                        key = "categories-${user.id}",
                        factory = CategoryViewModel.Factory
                    )

                    val uiState by categoryViewModel.uiState
                        .collectAsStateWithLifecycle()

                    val isCreating by categoryViewModel.isCreating
                        .collectAsStateWithLifecycle()

                    val isUpdating by categoryViewModel.isUpdating
                        .collectAsStateWithLifecycle()

                    val updateError by categoryViewModel.updateError
                        .collectAsStateWithLifecycle()

                    val isDeleting by categoryViewModel.isDeleting
                        .collectAsStateWithLifecycle()

                    val deleteError by categoryViewModel.deleteError
                        .collectAsStateWithLifecycle()

                    LaunchedEffect(categoryViewModel) {
                        categoryViewModel.messages.collect { message ->
                            withTimeoutOrNull(2000L) {
                                snackbarHostState.showSnackbar(message)
                            }
                        }
                    }

                    CategoryScreen(
                        state = uiState,
                        onRetry = categoryViewModel::loadCategories,
                        onAddCategory = categoryViewModel::createCategory,
                        isCreating = isCreating,
                        onEditCategory = categoryViewModel::updateCategory,
                        isUpdating = isUpdating,
                        updateError = updateError,
                        onClearUpdateError = categoryViewModel::clearUpdateError,
                        onDeleteCategory = categoryViewModel::deleteCategory,
                        isDeleting = isDeleting,
                        deleteError = deleteError,
                        onClearDeleteError = categoryViewModel::clearDeleteError
                    )
                }
            }
        }
    }
}
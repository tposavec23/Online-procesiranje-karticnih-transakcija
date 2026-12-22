package hr.foi.air.sevenpay.ui.catalogue.list

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.ViewModelProvider.AndroidViewModelFactory.Companion.APPLICATION_KEY
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import hr.foi.air.sevenpay.SevenPayApplication
import hr.foi.air.sevenpay.core.data.CatalogueRepository
import hr.foi.air.sevenpay.core.data.CategoryRepository
import hr.foi.air.sevenpay.core.model.ArticleFilter
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class CatalogueViewModel(
    private val catalogueRepository: CatalogueRepository,
    private val categoryRepository: CategoryRepository
) : ViewModel() {

    private val _state = MutableStateFlow<CatalogueUiState>(CatalogueUiState.Loading)
    val state: StateFlow<CatalogueUiState> = _state.asStateFlow()

    private val _categoriesState =
        MutableStateFlow<CatalogueCategoriesUiState>(CatalogueCategoriesUiState.Loading)
    val categoriesState: StateFlow<CatalogueCategoriesUiState> =
        _categoriesState.asStateFlow()

    private val _filter = MutableStateFlow(ArticleFilter())
    val filter: StateFlow<ArticleFilter> = _filter.asStateFlow()

    // The latest term the user asked for, and the term and filter the shown results belong to.
    private var searchTerm = ""
    private var loadedTerm = ""
    private var loadedFilter = ArticleFilter()

    private var loadJob: Job? = null
    private var loadMoreJob: Job? = null
    private var loadCategoriesJob: Job? = null

    // The screen reads this once to fill the search field when it is shown again.
    val currentQuery: String get() = searchTerm

    fun refreshCatalogue() {
        loadCategories()
        loadArticles()
    }

    fun loadCategories() {
        loadCategoriesJob?.cancel()
        loadCategoriesJob = viewModelScope.launch {
            _categoriesState.value = CatalogueCategoriesUiState.Loading

            try {
                val categories = categoryRepository.getCategories()
                val selectedId = _filter.value.categoryId

                if (selectedId != null && categories.none { it.id == selectedId }) {
                    onCategorySelected(null)
                }

                _categoriesState.value =
                    CatalogueCategoriesUiState.Success(categories)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _categoriesState.value = CatalogueCategoriesUiState.Error(
                    "Dohvat kategorija nije uspio. Provjerite vezu i pokušajte ponovno."
                )
            }
        }
    }

    fun onCategorySelected(categoryId: Int?) {
        applyFilter(_filter.value.copy(categoryId = categoryId))
    }

    fun applyFilter(filter: ArticleFilter) {
        if (filter == _filter.value) return

        _filter.value = filter
        startLoad(delayMillis = 0)
    }

    fun clearFilter() {
        applyFilter(ArticleFilter(categoryId = _filter.value.categoryId))
    }

    fun loadArticles() {
        startLoad(delayMillis = 0)
    }

    fun onQueryChange(value: String) {
        val term = value.trim()
        if (term == searchTerm) return

        searchTerm = term
        // Wait a moment after the last character, so a request is not sent for every key press.
        startLoad(delayMillis = SEARCH_DEBOUNCE_MS)
    }

    fun clearQuery() {
        searchTerm = ""
        startLoad(delayMillis = 0)
    }

    private fun startLoad(delayMillis: Long) {
        // A newer search makes the older request (and any "load more") obsolete.
        loadJob?.cancel()
        loadMoreJob?.cancel()
        loadJob = viewModelScope.launch {
            if (delayMillis > 0) delay(delayMillis)
            fetchFirstPage(searchTerm, _filter.value)
        }
    }

    private suspend fun fetchFirstPage(term: String, filter: ArticleFilter) {
        _state.value = CatalogueUiState.Loading
        _state.value = try {
            val articles = catalogueRepository.getArticles(PAGE_SIZE, 0, term, filter)
            loadedTerm = term
            loadedFilter = filter
            when {
                articles.isNotEmpty() -> CatalogueUiState.Success(
                    articles = articles,
                    hasMore = articles.size == PAGE_SIZE
                )
                term.isEmpty() && !filter.hasPriceOrStock -> CatalogueUiState.Empty
                else -> CatalogueUiState.NoResults(term)
            }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (term.isEmpty() && !filter.hasPriceOrStock) {
                CatalogueUiState.Error("Dohvat artikala nije uspio. Provjerite vezu i pokušajte ponovno.")
            } else {
                CatalogueUiState.Error("Pretraživanje nije uspjelo. Provjerite vezu i pokušajte ponovno.")
            }
        }
    }

    fun loadMore() {
        val current = _state.value as? CatalogueUiState.Success ?: return
        if (!current.hasMore || current.isLoadingMore) return
        if (loadJob?.isActive == true) return

        val term = loadedTerm
        val filter = loadedFilter
        _state.value = current.copy(isLoadingMore = true, loadMoreFailed = false)

        loadMoreJob = viewModelScope.launch {
            try {
                val next = catalogueRepository.getArticles(
                    PAGE_SIZE, current.articles.size, term, filter
                )
                _state.value = CatalogueUiState.Success(
                    articles = current.articles + next,
                    hasMore = next.size == PAGE_SIZE
                )
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _state.value = current.copy(isLoadingMore = false, loadMoreFailed = true)
            }
        }
    }

    companion object {
        private const val PAGE_SIZE = 10
        private const val SEARCH_DEBOUNCE_MS = 300L

        val Factory: ViewModelProvider.Factory = viewModelFactory {
            initializer {
                val application = this[APPLICATION_KEY] as SevenPayApplication
                CatalogueViewModel(
                    application.container.catalogueRepository,
                    application.container.categoryRepository
                )
            }
        }
    }
}
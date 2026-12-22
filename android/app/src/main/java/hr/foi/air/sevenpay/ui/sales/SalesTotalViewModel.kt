package hr.foi.air.sevenpay.ui.sales

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.ViewModelProvider.AndroidViewModelFactory.Companion.APPLICATION_KEY
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import hr.foi.air.sevenpay.SevenPayApplication
import hr.foi.air.sevenpay.core.data.TransactionRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.time.LocalDate
import java.time.ZoneId
import java.time.DayOfWeek
class SalesTotalViewModel(
    private val transactionRepository: TransactionRepository,
    private val zone: ZoneId = ZoneId.systemDefault()
) : ViewModel() {

    private val _state = MutableStateFlow(
        LocalDate.now(zone).let { today -> SalesTotalUiState(from = today, to = today) }
    )
    val state: StateFlow<SalesTotalUiState> = _state.asStateFlow()

    // The request for the previous period, cancelled when the merchant picks a new one.
    private var loadJob: Job? = null

    fun setFrom(date: LocalDate) {
        _state.update { it.copy(from = date, period = null) }
        load()
    }

    fun setTo(date: LocalDate) {
        _state.update { it.copy(to = date, period = null) }
        load()
    }

    // Every quick period ends today; a week starts on Monday.
    fun selectPeriod(period: QuickPeriod) {
        val today = LocalDate.now(zone)
        val from = when (period) {
            QuickPeriod.TODAY -> today
            QuickPeriod.THIS_WEEK -> today.with(DayOfWeek.MONDAY)
            QuickPeriod.THIS_MONTH -> today.withDayOfMonth(1)
        }
        _state.update { it.copy(from = from, to = today, period = period) }
        load()
    }

    // Called whenever the screen opens: the ViewModel outlives the screen, so a sale made in the meantime
    // would otherwise be missing. A quick period is picked again, in case the day changed since.
    fun refresh() {
        val period = _state.value.period
        if (period != null) selectPeriod(period) else load()
    }

    fun load() {
        loadJob?.cancel()
        val (from, to) = _state.value.let { it.from to it.to }

        if (to.isBefore(from)) {
            _state.update { it.copy(result = SalesTotalResult.Error("Datum \"do\" ne smije biti prije datuma \"od\".")) }
            return
        }

        loadJob = viewModelScope.launch {
            _state.update { it.copy(result = SalesTotalResult.Loading) }
            val result = try {
                // The backend excludes "to", so the last chosen day ends at the start of the next day.
                val total = transactionRepository.salesTotal(
                    from = from.atStartOfDay(zone).toInstant(),
                    to = to.plusDays(1).atStartOfDay(zone).toInstant()
                )
                SalesTotalResult.Success(total)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                SalesTotalResult.Error("Dohvat ukupne prodaje nije uspio. Provjerite vezu i pokušajte ponovno.")
            }
            _state.update { it.copy(result = result) }
        }
    }

    companion object {
        val Factory: ViewModelProvider.Factory = viewModelFactory {
            initializer {
                val application = this[APPLICATION_KEY] as SevenPayApplication
                SalesTotalViewModel(application.container.transactionRepository)
            }
        }
    }
}
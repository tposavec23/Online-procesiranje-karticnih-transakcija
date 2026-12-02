package hr.foi.air.sevenpay.ui.admin.users

object CreateUserErrorMessages {
    const val GENERAL = "Kreiranje računa nije uspjelo. Provjerite vezu i pokušajte ponovno."

    fun forField(field: String?, code: String): String = when (code) {
        "required" -> "${label(field)} je obavezno polje."
        "too_long" -> if (field == "password") "Lozinka je predugačka." else "${label(field)} može imati najviše 50 znakova."
        "too_short" -> "Lozinka mora imati najmanje 8 znakova."
        "username_taken" -> "Korisničko ime je već zauzeto."
        "invalid" -> "Odaberite ulogu."
        else -> GENERAL
    }

    private fun label(field: String?): String = when (field) {
        "firstName" -> "Ime"
        "lastName" -> "Prezime"
        "username" -> "Korisničko ime"
        "password" -> "Lozinka"
        else -> "Polje"
    }
}
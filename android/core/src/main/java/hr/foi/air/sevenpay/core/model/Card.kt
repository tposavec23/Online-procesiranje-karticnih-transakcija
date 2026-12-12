package hr.foi.air.sevenpay.core.model

private const val MIN_NUMBER_LENGTH = 13

class Card private constructor(
    val number: String,
    val expiry: String // YYMM
) {
    override fun toString(): String = "Card(number=${maskNumber(number)})"

    companion object {
        const val MAX_NUMBER_LENGTH = 19
        const val EXPIRY_LENGTH = 4

        fun createOrNull(number: String, expiry: String): Card? =
            if (isValidNumber(number) && isValidExpiry(expiry)) Card(number, expiry) else null

        fun isValidNumber(number: String): Boolean =
            number.length in MIN_NUMBER_LENGTH..MAX_NUMBER_LENGTH && number.all { it in '0'..'9' } && passesLuhn(number)

        fun isValidExpiry(expiry: String): Boolean =
            expiry.length == EXPIRY_LENGTH && expiry.all { it in '0'..'9' } && expiry.substring(2).toInt() in 1..12
    }
}

private fun passesLuhn(number: String): Boolean {
    val sum = number.reversed().withIndex().sumOf { (index, char) ->
        val digit = char - '0'
        when {
            index % 2 == 0 -> digit
            digit * 2 > 9 -> digit * 2 - 9
            else -> digit * 2
        }
    }

    return sum % 10 == 0
}

private fun maskNumber(number: String): String =
    number.take(6) + "*".repeat(number.length - 10) + number.takeLast(4)

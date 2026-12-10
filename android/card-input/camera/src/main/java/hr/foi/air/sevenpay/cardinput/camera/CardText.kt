package hr.foi.air.sevenpay.cardinput.camera

import hr.foi.air.sevenpay.core.model.Card

private val expiryPattern = Regex("""(?<!\d)(0[1-9]|1[0-2])\s?/\s?(?:20)?(\d{2})(?!\d)""")

internal fun parseCard(text: String): Card? {
    // Only a whole line counts, so a part of an IBAN or of a longer number is never taken.
    val number = text.lines().map { it.replace(" ", "") }.firstOrNull(Card::isValidNumber) ?: return null
    // A card can show several dates (valid from, valid thru), so the latest one is the expiry.
    val yymm = expiryPattern.findAll(text).map { it.groupValues[2] + it.groupValues[1] }.maxOrNull() ?: return null

    return Card.createOrNull(number, yymm)
}

package hr.foi.air.sevenpay.ui.admin.users

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ArrowBackIosNew
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.core.model.Role
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.DeactivatedRed
import hr.foi.air.sevenpay.ui.theme.PrimaryText
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.SegmentBackground
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme

@Composable
fun CreateUserScreen(
    state: CreateUserUiState,
    onFirstNameChange: (String) -> Unit,
    onLastNameChange: (String) -> Unit,
    onUsernameChange: (String) -> Unit,
    onPasswordChange: (String) -> Unit,
    onRoleChange: (Role) -> Unit,
    onSubmit: () -> Unit,
    onBack: () -> Unit
) {
    Column(modifier = Modifier.fillMaxSize()) {
        Column(
            modifier = Modifier
                .weight(1f)
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp)
        ) {
            Spacer(Modifier.height(16.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(
                    modifier = Modifier
                        .size(48.dp)
                        .clip(RoundedCornerShape(14.dp))
                        .background(SegmentBackground)
                        .border(1.dp, Border, RoundedCornerShape(14.dp))
                        .clickable(onClick = onBack),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(
                        imageVector = Icons.Rounded.ArrowBackIosNew,
                        contentDescription = "Natrag na popis korisnika",
                        tint = PrimaryText,
                        modifier = Modifier.size(18.dp)
                    )
                }
                Spacer(Modifier.width(12.dp))
                Text("Novi korisnik", fontSize = 22.sp, fontWeight = FontWeight.Bold)
            }
            Spacer(Modifier.height(20.dp))

            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                FormField(
                    label = "Ime",
                    value = state.firstName,
                    onValueChange = onFirstNameChange,
                    enabled = !state.isSubmitting,
                    errorMessage = state.fieldErrors["firstName"],
                    modifier = Modifier.weight(1f)
                )
                FormField(
                    label = "Prezime",
                    value = state.lastName,
                    onValueChange = onLastNameChange,
                    enabled = !state.isSubmitting,
                    errorMessage = state.fieldErrors["lastName"],
                    modifier = Modifier.weight(1f)
                )
            }
            Spacer(Modifier.height(16.dp))
            FormField(
                label = "Korisničko ime",
                value = state.username,
                onValueChange = onUsernameChange,
                enabled = !state.isSubmitting,
                errorMessage = state.fieldErrors["username"]
            )
            Spacer(Modifier.height(16.dp))
            FormField(
                label = "Početna lozinka",
                value = state.password,
                onValueChange = onPasswordChange,
                enabled = !state.isSubmitting,
                errorMessage = state.fieldErrors["password"],
                isPassword = true
            )
            if (state.fieldErrors["password"] == null) {
                Spacer(Modifier.height(6.dp))
                Text(
                    text = "Najmanje 8 znakova. Korisnik je može promijeniti nakon prijave.",
                    fontSize = 12.sp,
                    color = SecondaryText
                )
            }
            Spacer(Modifier.height(16.dp))

            Text("Uloga", fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = PrimaryText)
            Spacer(Modifier.height(6.dp))
            RoleSelector(
                selected = state.role,
                onSelect = onRoleChange,
                enabled = !state.isSubmitting
            )
        }

        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            state.generalError?.let {
                Text(
                    text = it,
                    color = DeactivatedRed,
                    fontSize = 14.sp,
                    textAlign = TextAlign.Center,
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(bottom = 12.dp)
                )
            }
            Button(
                onClick = onSubmit,
                enabled = !state.isSubmitting,
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = Raspberry,
                    contentColor = Color.White,
                    disabledContainerColor = Raspberry.copy(alpha = 0.6f),
                    disabledContentColor = Color.White
                ),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(52.dp)
            ) {
                if (state.isSubmitting) {
                    CircularProgressIndicator(
                        color = Color.White,
                        strokeWidth = 2.dp,
                        modifier = Modifier.size(22.dp)
                    )
                } else {
                    Text("Kreiraj račun", fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
                }
            }
            Spacer(Modifier.height(8.dp))
            TextButton(
                onClick = onBack,
                enabled = !state.isSubmitting
            ) {
                Text(
                    text = "Odustani",
                    color = Raspberry,
                    fontSize = 16.sp,
                    fontWeight = FontWeight.SemiBold
                )
            }
        }
    }
}

@Composable
private fun FormField(
    label: String,
    value: String,
    onValueChange: (String) -> Unit,
    enabled: Boolean,
    errorMessage: String?,
    modifier: Modifier = Modifier,
    isPassword: Boolean = false
) {
    Column(modifier = modifier) {
        Text(label, fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = PrimaryText)
        Spacer(Modifier.height(6.dp))
        OutlinedTextField(
            value = value,
            onValueChange = onValueChange,
            enabled = enabled,
            singleLine = true,
            isError = errorMessage != null,
            supportingText = errorMessage?.let { { Text(it) } },
            visualTransformation = if (isPassword) PasswordVisualTransformation() else VisualTransformation.None,
            keyboardOptions = KeyboardOptions(
                keyboardType = if (isPassword) KeyboardType.Password else KeyboardType.Text
            ),
            shape = RoundedCornerShape(12.dp),
            colors = OutlinedTextFieldDefaults.colors(
                focusedContainerColor = Color.White,
                unfocusedContainerColor = Color.White,
                disabledContainerColor = Color.White,
                errorContainerColor = Color.White,
                unfocusedBorderColor = Border,
                focusedBorderColor = Raspberry,
                errorBorderColor = DeactivatedRed,
                errorSupportingTextColor = DeactivatedRed
            ),
            modifier = Modifier.fillMaxWidth()
        )
    }
}

@Composable
private fun RoleSelector(
    selected: Role,
    onSelect: (Role) -> Unit,
    enabled: Boolean
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .background(SegmentBackground, RoundedCornerShape(14.dp))
            .padding(4.dp)
    ) {
        RoleOption(
            label = "Trgovac",
            isSelected = selected == Role.MERCHANT,
            enabled = enabled,
            onClick = { onSelect(Role.MERCHANT) },
            modifier = Modifier.weight(1f)
        )
        RoleOption(
            label = "Administrator",
            isSelected = selected == Role.ADMIN,
            enabled = enabled,
            onClick = { onSelect(Role.ADMIN) },
            modifier = Modifier.weight(1f)
        )
    }
}

@Composable
private fun RoleOption(
    label: String,
    isSelected: Boolean,
    enabled: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    Box(
        modifier = modifier
            .height(44.dp)
            .clip(RoundedCornerShape(10.dp))
            .background(if (isSelected) Color.White else Color.Transparent)
            .clickable(enabled = enabled, onClick = onClick),
        contentAlignment = Alignment.Center
    ) {
        Text(
            text = label,
            fontSize = 15.sp,
            fontWeight = if (isSelected) FontWeight.SemiBold else FontWeight.Medium,
            color = if (isSelected) PrimaryText else SecondaryText
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun CreateUserScreenPreview() {
    SevenPayTheme {
        CreateUserScreen(
            state = CreateUserUiState(
                firstName = "Petra",
                lastName = "Novak",
                username = "pnovak",
                password = "lozinka123"
            ),
            onFirstNameChange = {},
            onLastNameChange = {},
            onUsernameChange = {},
            onPasswordChange = {},
            onRoleChange = {},
            onSubmit = {},
            onBack = {}
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun CreateUserScreenErrorPreview() {
    SevenPayTheme {
        CreateUserScreen(
            state = CreateUserUiState(
                firstName = "Petra",
                lastName = "Novak",
                username = "akovac",
                password = "lozinka123",
                fieldErrors = mapOf("username" to "Korisničko ime je već zauzeto.")
            ),
            onFirstNameChange = {},
            onLastNameChange = {},
            onUsernameChange = {},
            onPasswordChange = {},
            onRoleChange = {},
            onSubmit = {},
            onBack = {}
        )
    }
}
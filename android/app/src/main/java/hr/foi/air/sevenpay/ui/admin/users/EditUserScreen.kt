package hr.foi.air.sevenpay.ui.admin.users

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ArrowBackIosNew
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.core.model.Role
import hr.foi.air.sevenpay.core.model.User
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.PrimaryText
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.SegmentBackground
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.ui.text.style.TextAlign
import hr.foi.air.sevenpay.ui.theme.DeactivatedRed

@Composable
fun EditUserScreen(
    state: EditUserUiState,
    onRoleChange: (Role) -> Unit,
    onSave: () -> Unit,
    onBack: () -> Unit,
    isOwnAccount: Boolean,
) {
    val user = state.user ?: return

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
                        .clickable(enabled = !state.isSaving, onClick = onBack),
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
                Text("Uredi korisnika", fontSize = 22.sp, fontWeight = FontWeight.Bold)
            }
            Spacer(Modifier.height(20.dp))

            UserInfoCard(user)
            Spacer(Modifier.height(16.dp))

            Text("Uloga", fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = PrimaryText)
            Spacer(Modifier.height(6.dp))
            RoleSelector(
                selected = state.selectedRole,
                onSelect = onRoleChange,
                enabled = !state.isSaving && !isOwnAccount
            )
            if (isOwnAccount) {
                Spacer(Modifier.height(6.dp))
                Text(
                    text = "Ne možete promijeniti vlastitu ulogu.",
                    fontSize = 12.sp,
                    color = SecondaryText
                )
            }
        }

        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            state.error?.let {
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
                onClick = onSave,
                enabled = state.hasChanges && !state.isSaving,
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = Raspberry,
                    contentColor = Color.White,
                    disabledContainerColor = Raspberry.copy(alpha = 0.4f),
                    disabledContentColor = Color.White
                ),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(52.dp)
            ) {
                if (state.isSaving) {
                    CircularProgressIndicator(
                        color = Color.White,
                        strokeWidth = 2.dp,
                        modifier = Modifier.size(22.dp)
                    )
                } else {
                    Text("Spremi promjene", fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
                }
            }
            Spacer(Modifier.height(8.dp))
            TextButton(onClick = onBack, enabled = !state.isSaving) {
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
private fun UserInfoCard(user: User) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        Column(modifier = Modifier.padding(16.dp)) {
            InfoRow(label = "Ime i prezime", value = "${user.firstName} ${user.lastName}")
            Spacer(Modifier.height(12.dp))
            InfoRow(label = "Korisničko ime", value = user.username)
        }
    }
}

@Composable
private fun InfoRow(label: String, value: String) {
    Column {
        Text(label, fontSize = 13.sp, color = SecondaryText)
        Spacer(Modifier.height(2.dp))
        Text(value, fontSize = 16.sp, fontWeight = FontWeight.SemiBold, color = PrimaryText)
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun EditUserScreenPreview() {
    val user = User(2, "Ana", "Kovač", "akovac", Role.MERCHANT, true)
    SevenPayTheme {
        EditUserScreen(
            isOwnAccount = false,
            state = EditUserUiState(user = user, selectedRole = Role.ADMIN),
            onRoleChange = {},
            onSave = {},
            onBack = {}
        )
    }
}
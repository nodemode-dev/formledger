package ai.nodemode.formledger

import android.content.Context
import android.net.Uri
import android.util.Base64

object Files {
    const val MAX_SAVE_BYTES = 50L * 1024 * 1024

    fun decode(data: String): ByteArray? = runCatching {
        if (data.length > MAX_SAVE_BYTES * 4 / 3 + 4) return null
        Base64.decode(data, Base64.NO_WRAP)
    }.getOrNull()?.takeIf { it.size <= MAX_SAVE_BYTES }

    fun write(context: Context, to: Uri, bytes: ByteArray): Boolean = runCatching {
        context.contentResolver.openOutputStream(to, "wt")?.use { it.write(bytes) } != null
    }.getOrDefault(false)

    fun safeName(name: String): String = name.replace(Regex("[\\\\/:*?\"<>|\\p{Cntrl}]"), "_").take(120).ifBlank { "FormLedger file" }
}

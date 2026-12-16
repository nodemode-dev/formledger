package ai.nodemode.formledger

import android.app.Application

class FormledgerApp : Application() {
    val engine: Engine by lazy { Engine(this) }
}

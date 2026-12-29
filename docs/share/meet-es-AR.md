# Usá el micrófono del celu en Google Meet con Windows

[Descarga para Windows](https://github.com/maskarauder/MicDrop/releases/latest) · [iPhone](https://apps.apple.com/ar/app/micdrop-audio/id6834570593) · [Android](https://play.google.com/store/apps/details?id=com.maskarauder.micdrop) · [English](meet.md)

¿Tenés cámara en la compu y unos buenos auriculares sin micrófono?
Dejá los auriculares conectados a la compu. Poné el celu cerca, abrí MicDrop
y entrá a Meet solo desde la compu. Podés probar el sonido antes de sumarte
a la reunión.

**Qué necesitás.** Una compu con Windows 11 x64 y un iPhone con iOS 17 o
posterior o un celu Android 12 o posterior con arm64, en la misma red local.
La compu puede estar conectada por cable. La app de Windows y el
[APK de desarrollo para Android](https://github.com/maskarauder/MicDrop#download--quick-start)
son gratis. En cada tienda se paga una sola vez al precio local. Los controles
de MicDrop están en inglés. Para esta prueba necesitás un cable de audio
virtual aparte. Si solo querés entrar por teléfono, fijate si podés usar la
[opción de llamada de Google](https://support.google.com/meet/answer/9518557?hl=es-419).

## Qué elegís en cada aplicación

| Aplicación | Opción | Elegí |
| --- | --- | --- |
| MicDrop en la compu | Phone microphone destination | **CABLE Input** |
| Meet en la compu | Micrófono | **CABLE Output** |
| Meet en la compu | Bocina | Los auriculares de la compu |

1. **Prepará la compu.** Cerrá las otras apps que usen el micrófono. Si el
   servidor está activo, avisá antes de tocar **Stop host**. Se desconectan
   todos. Seguí los [pasos para configurar el cable](https://github.com/wblakeseymour/MicDrop/blob/370239715956266b7999acf8b11437a350637038/guides/es-AR.md).
   Con VB-CABLE, tocá **Refresh devices** y usá la tabla de arriba. Elegí
   los auriculares como salida en Windows y en **Desktop audio source**.
   Dejá desactivada la opción de escucharte. En **Connection → LAN adapter**, elegí
   tu red. Hacé clic en **Save settings** y después en **Start host**.
2. **Conectá el celu.** Activá **Send microphone** y desactivá **Play desktop audio**.
   Si ya lo vinculaste, tocá **Reconnect**. Si es la primera vez, en la
   compu elegí **Phones → Pair a phone**. En MicDrop, tocá **Scan pairing QR**,
   escaneá el código privado y tocá **Connect**. Aprobá la solicitud en la
   compu solo si coinciden los dos identificadores. Si se vinculó pero quedó
   sin conectar, tocá **Reconnect**. Dale permiso para usar el micrófono
   cuando te lo pida. Dejá MicDrop abierto. Tu voz ya llega a la compu.
3. **Probá el sonido antes de entrar.** En la [vista previa de Meet](https://support.google.com/meet/answer/10409699?hl=es-419),
   abrí **Más opciones → Configuración → Audio** y elegí los dos dispositivos
   de la tabla. Dale permiso a Meet y activá el micrófono. En la vista
   previa, elegí **Bocina → Probar bocina**. El sonido tendría que salir
   solo por los auriculares.

**¿Qué micrófono está tomando Meet?** Contá en voz alta. Desactivá
**Send microphone** en el celu. Cuando se habilite la opción, volvé a
activarla. La barra de Meet debería dejar de moverse al ritmo de tu voz y
después volver a moverse. Si nunca para, fijate si elegiste el micrófono de
la compu. Si nunca se mueve, revisá el [permiso de Meet](https://support.google.com/meet/answer/10620276?hl=es-419)
y las dos puntas del cable. Si hay eco, resolvelo antes de entrar. El Wi-Fi
puede agregar algo de demora.

**Al terminar.** Aunque te silencies en Meet, el celu puede seguir mandando
tu voz a la compu. Tocá **Stop** en el celu. Si la próxima vez solo querés
escuchar, activá **Play desktop audio** y desactivá **Send microphone**
antes de volver a conectarte.

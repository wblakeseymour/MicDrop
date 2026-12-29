# Usá el micrófono del celu para el chat de voz de Steam en Windows

[Descarga para Windows](https://github.com/maskarauder/MicDrop/releases/latest) · [Android](https://play.google.com/store/apps/details?id=com.maskarauder.micdrop) · [iPhone](https://apps.apple.com/ar/app/micdrop-audio/id6834570593) · [English](steam.md)

¿Se rompió el micrófono de tus auriculares pero seguís escuchando bien?
Dejalos enchufados a la compu para escuchar el juego como siempre. Poné
el celu cerca tuyo y usá MicDrop para hablar. Tu voz viaja por Wi-Fi y puede
llegar con algo de demora. Hacé la prueba de Steam antes de entrar al chat.

**Antes de comprar**, fijate si tenés Windows 11 x64 y un celu con Android 12+
arm64 o un iPhone con iOS 17+. También necesitás un cable de audio virtual
aparte en la compu. Usá la misma red de casa. La compu puede estar conectada
por Ethernet. La app de Windows y las
[versiones de desarrollo](https://github.com/maskarauder/MicDrop#download--quick-start)
son gratis. La de desarrollo para iPhone requiere firma. En cada tienda
pagás una sola vez al precio local. Los controles de MicDrop están en inglés.

## Cómo hacer que tu voz llegue a Steam

Con [VB-CABLE](https://vb-audio.com/Cable/), tu voz entra al cable desde
MicDrop y sale del cable hacia Steam. Dejá desactivada la opción de
escucharte en Windows.

| Aplicación | Opción | Elegí |
| --- | --- | --- |
| MicDrop en la compu | Phone microphone destination | **CABLE Input** |
| Chat de voz de Steam | Entrada | **CABLE Output** |
| Chat de voz de Steam | Salida | Los auriculares de la compu |

1. **Prepará la compu.** Cerrá las apps que puedan usar el micrófono.
   Si necesitás parar el servidor para cambiar de dispositivo, avisá antes
   de tocar **Stop host**. Se desconectan todos. Buscá «Usá el celu como
   micrófono» en la [guía para Windows](https://github.com/wblakeseymour/MicDrop/blob/370239715956266b7999acf8b11437a350637038/guides/es-AR.md).
   En **Audio**, hacé clic en **Refresh devices**. Elegí los auriculares en
   **Desktop audio source** y el destino de la tabla para el micrófono.
   En **Connection → LAN adapter**, elegí tu red. Hacé clic en **Save settings**
   y después en **Start host**.
2. **Conectá el celu.** Si ya está conectado, tocá **Stop** primero.
   Activá **Microphone → Send microphone** y después desactivá
   **Audio output → Play desktop audio**. Dale permiso a MicDrop para usar
   el micrófono y, en el iPhone, para acceder a la red local. Si ya
   vinculaste la compu, tocá **Reconnect**. Si es la primera vez, abrí
   **Phones → Pair a phone** en la compu. En el celu, tocá **Connection setup → Scan pairing QR**,
   escaneá el código privado y tocá **Connect**. Dejá la app abierta. Aprobá
   en la compu solo si los identificadores coinciden. Si ya quedó vinculada
   pero todavía no se conectó, tocá **Reconnect**. Ahora tu voz puede llegar a la compu.
3. **Probá el micrófono en Steam.** Para la prueba, dejá activo solo el
   micrófono de tu celu. La compu mezcla todos los micrófonos activos.
   Abrí **Amigos y chat → engranaje → Voz**.
   Elegí la [entrada y la salida](https://help.steampowered.com/es-419/faqs/view/1E45-57ED-9153-7EF4)
   de la tabla. Bajá el volumen de los auriculares, hacé clic en
   [Iniciar prueba de micrófono](https://help.steampowered.com/es-419/faqs/view/7DD6-C783-D141-A720)
   y contá en voz alta. Si no te escuchás, fijate en MicDrop en la compu
   si tu celu está silenciado. Cuando quieras hablar, hacé clic en **Unmute**
   para ese celu.

## ¿Steam está usando el micrófono de la notebook?

Desactivá **Send microphone**. En unos instantes deberías dejar de escuchar
tu voz en la prueba. Si seguís escuchándote, fijate si Steam tiene
**CABLE Output** como entrada. Cuando se habilite la opción, volvé a activar
el micrófono del celu y probá otra vez. Terminá la prueba antes de entrar al chat.

**En Steam funciona pero en el juego no me escuchan.** Revisá qué micrófono
usa el juego y qué tecla tenés que apretar para hablar. Al abrirse, el juego
puede elegir otro dispositivo. Cada juego tiene su propia configuración.

**Cuando termines**, tocá **Stop** en el celu. Aunque sueltes la tecla para
hablar o salgas del chat de Steam, el celu puede seguir mandando tu voz a la compu.

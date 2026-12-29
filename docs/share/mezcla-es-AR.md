# Probá tu pódcast con los auriculares que usa tu público

[App gratis para Windows](https://github.com/maskarauder/MicDrop/releases/latest) · [iPhone](https://apps.apple.com/ar/app/micdrop-audio/id6834570593) · [Android](https://play.google.com/store/apps/details?id=com.maskarauder.micdrop) · [English](podcast.md)

¿Se entiende la primera palabra cuando baja la música de la intro? Repetí ese tramo
desde la compu. Escuchalo con tus auriculares y pedile a quien conduce con vos que
lo escuche con los suyos. Bajá la música en el editor y volvé a darle play.
Así pueden comparar los cambios sin mandarse un archivo nuevo a cada rato.

**Qué necesitás.** Usá una compu con Windows 11 x64 y conectá los celus a la misma
red local. La compu puede estar conectada por cable. Cada celu necesita MicDrop
para iOS 17 o posterior, o Android 12 o posterior con arm64. En cada tienda se paga
una sola vez al precio local. La app para la compu y las
[versiones para desarrollo](https://github.com/maskarauder/MicDrop#download--quick-start)
son gratis. Para escuchar no hace falta dar acceso al micrófono ni instalar otro
controlador de audio.

## Escuchá la primera versión

1. Reproducí el audio por la salida que usás en Windows. En MicDrop, elegí esa misma
   salida en **Audio**. Si no querés que suenen los parlantes de la compu, usá
   auriculares también ahí. Silenciá las notificaciones privadas porque se comparte
   todo lo que suena por esa salida.
2. En **Connection**, elegí el adaptador de tu red local. Hacé clic en **Save settings**
   y después en **Start host**. En **Phones**, elegí **Pair a phone**.
3. Ponete los auriculares y arrancá con el volumen del celu bajo. Dejá **Play desktop audio**
   activado y **Send microphone** desactivado. En la app del celu, tocá **Scan pairing QR**,
   escaneá el código privado de la compu y tocá **Connect**. Aprobá la solicitud en la
   compu solo si los identificadores coinciden. Si ya vinculaste el celu y la conexión
   no arrancó, tocá **Reconnect**.
4. Para sumar a otra persona, dejá conectado el primer celu y generá un código nuevo
   para el segundo. Pueden escuchar hasta cuatro celus a la vez, cada uno con su volumen.

**Hacé tres pasadas.** Fijate si la música tapa alguna palabra, si un corte deja una
respiración a medias y si cambia mucho el volumen de una voz a otra. Comparen lo que
escucharon frase por frase. Cada celu puede tener un retraso distinto y Bluetooth
suma demora. Para ajustar la sincronización, escuchá directamente desde la compu.

**Si en el celu escuchás Windows pero no el editor**, fijate si el editor usa ASIO o el
modo exclusivo. Probá el modo compartido de Windows en la salida que elegiste o exportá
un fragmento y abrilo en un reproductor común. MicDrop capta la
[mezcla compartida de Windows](https://github.com/maskarauder/MicDrop/blob/6568709b/docs/PLATFORM_AUDIO.md#windows-host).

## Prueba de mic en Audacity

¿El medidor sigue el ritmo de tu voz aunque ya tocaste **Stop** en MicDrop?
Capaz que Audacity está tomando el micrófono de la compu. Cerrá las apps de
llamadas y de streaming. Probá con un solo celu. Tu voz llega a la compu
durante la prueba. Podés hacerla sin grabar.

1. Avisales a quienes estén escuchando. **Stop host** desconecta a todos.
   Seguí los [pasos para configurar el cable](https://github.com/wblakeseymour/MicDrop/blob/370239715956266b7999acf8b11437a350637038/guides/es-AR.md).
   Si usás VB-CABLE, MicDrop envía tu voz a **CABLE Input**. En
   **Configuración de audio** de Audacity (**Conf. audio** en 3.7), elegí
   **CABLE Output** para grabar y los auriculares para reproducir.
2. En Audacity 4, hacé clic en el micrófono de la barra y activá el medidor
   para verlo sin grabar. En 3.7, hacé clic derecho en el medidor de grabación
   y elegí **Habilitar monitorización silenciosa**. En ambas versiones, dejá
   desactivada la opción de escucharte para evitar el acople.
3. En el celu, activá **Send microphone**, desactivá **Play desktop audio**
   y tocá **Reconnect**. Dale permiso a la app si te lo pide. Con MicDrop
   abierto, contá en voz alta y desactivá **Send microphone**. Cuando se
   habilite la opción, volvé a activarla. Después tocá **Stop**. Las barras
   deberían bajar, volver a subir y bajar otra vez. Dejá las opciones como
   estaban antes de la prueba, incluido el micrófono del celu.

## Si querés grabar una nota de voz en OBS

Avisales a quienes estén escuchando antes de tocar **Stop host** porque se van a
desconectar todos. Seguí la [guía para Windows](https://github.com/maskarauder/MicDrop/blob/6568709b/docs/VIRTUAL_AUDIO_CABLE.md#windows-11)
para instalar un cable de audio virtual aparte y actualizar la lista de dispositivos.
Con VB-CABLE, elegí **CABLE Input** en **Phone microphone destination** de MicDrop y
**CABLE Output** como micrófono en OBS. Usá otra salida para escuchar la compu y
desactivá el monitoreo de la entrada para evitar el acople.

Volvé a tocar **Start host**. En el celu, activá **Send microphone**, volvé a conectarte
y dale permiso a la app si te lo pide. Probá el medidor de OBS en privado antes de
grabar. Cuando termines, tocá **Stop** en el celu. La grabación la hace OBS.
Las voces de los celus que tienen el micrófono activo llegan en una sola mezcla.
No vas a tener una pista separada por persona.

[Guía de conexión en español rioplatense](https://github.com/wblakeseymour/MicDrop/blob/370239715956266b7999acf8b11437a350637038/guides/es-AR.md) · [Video y fichas](README.md)

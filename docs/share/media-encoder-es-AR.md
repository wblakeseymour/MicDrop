# Escuchá en el celu el aviso de fin de exportación de Adobe Media Encoder

[Descarga para Windows](https://github.com/maskarauder/MicDrop/releases/latest) · [Android](https://play.google.com/store/apps/details?id=com.maskarauder.micdrop) · [iPhone](https://apps.apple.com/ar/app/micdrop-audio/id6834570593) · [English](media-encoder.md)

¿Dejaste un video largo exportándose? Conectá los auriculares al celu
y escuchá el aviso con la pantalla del celu bloqueada. MicDrop transmite
el sonido de una salida de Windows por la red de tu casa. Dejá la compu
encendida y sin suspenderse.

**Antes de comprar, hacé una prueba en la compu.** En Adobe Media Encoder,
andá a [Editar → Preferencias → General](https://helpx.adobe.com/ar/media-encoder/desktop/encoding-quick-start-and-basics/preferences.html) y activá
**Reproducir sonido al finalizar la codificación**. Agregá un solo video
cortito a la cola vacía e iniciá la codificación. Fijate qué suena cuando
termina la cola. Si hay errores, [el aviso suena distinto](https://helpx.adobe.com/ar/media-encoder/desktop/encoding-and-exporting/encode-export-video-audio.html).
Revisá el estado de cada trabajo en la compu.

## Cómo escuchar el aviso en los auriculares del celu

Necesitás Windows 11 x64 y un iPhone con iOS 17+ o un celu con Android 12+
arm64. La app de Windows y las [versiones de desarrollo](https://github.com/maskarauder/MicDrop#download--quick-start)
son gratis. La de desarrollo para iPhone requiere firma. En cada tienda
pagás una sola vez al precio local. Los controles de MicDrop están en inglés.
Para escuchar no necesitás un cable virtual ni dar permiso para usar el micrófono.

1. **Elegí la salida por la que escuchaste el aviso.** Si tenés que cambiarla,
   avisales a los demás antes de tocar **Stop host** porque se van a desconectar.
   En MicDrop, en la compu, elegí la salida en **Audio → Desktop audio source**.
   En **Connection**, elegí el **LAN adapter** de tu red de casa. Hacé clic en
   **Save settings** y después en **Start host**. Si Windows pide acceso a la red,
   seguí los pasos de la [guía de Windows](https://github.com/maskarauder/MicDrop/blob/v0.1.8/docs/WINDOWS_DESKTOP.md#start-without-a-console) (en inglés).
2. **Conectá el celu al Wi-Fi de casa.** La compu puede estar conectada por
   Ethernet. Si el celu ya está conectado a MicDrop, primero tocá **Stop**.
   Activá **Audio output → Play desktop audio** y dejá desactivada la opción
   **Microphone → Send microphone**. En iPhone,
   permití el acceso a la red local. Si ya guardaste la compu, tocá
   **Reconnect**. Si es la primera vez, abrí **Phones → Pair a phone** en
   la compu. En el celu, tocá **Connection setup → Scan pairing QR**.
   Escaneá el código privado y tocá **Connect**. Aprobá en la compu solo si
   los identificadores coinciden.
   Si se vinculó pero no se conectó, tocá **Reconnect**.
3. **Exportá otro video corto.** Empezá con el volumen del celu bajo.
   Bloqueá la pantalla y escuchá desde otra habitación. Si escuchás el aviso,
   probá con la cola larga. Cuando termines, tocá **Stop** en el celu.

## Si no escuchás el aviso

| Qué pasa | Qué podés revisar |
| --- | --- |
| Tampoco suena en la compu | Revisá la opción de sonido y el mezclador de volumen de Windows. Si solo aparece un cartel sin sonido, no hay audio que transmitir. |
| En el celu escuchás otros sonidos de la compu | Fijate por qué salida suena el aviso. El navegador y el editor pueden usar dispositivos distintos. |
| Solo se escucha con el celu desbloqueado | Probá un video más largo con la pantalla bloqueada. En Android, revisá los [ajustes de reproducción en segundo plano](https://github.com/maskarauder/MicDrop/blob/v0.1.8/docs/BETA_TESTING.md#background-battery-and-permission-settings) (en inglés). |

Quienes estén escuchando también pueden oír otros sonidos de esa salida.
Los parlantes de la compu pueden seguir sonando. Si te llaman o se corta
el Wi-Fi, te podés perder el aviso. MicDrop no monitorea la cola ni repite
avisos. Para trabajos importantes, seguí revisando la compu.

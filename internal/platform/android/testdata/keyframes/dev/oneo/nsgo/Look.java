package dev.oneo.nsgo;

/** The six style fields Keyframes applies, without an Android view. */
final class Look {
    float opacity, scaleX, scaleY, rotation, translateX, translateY;

    Look copy() {
        Look result = new Look();
        result.opacity = opacity;
        result.scaleX = scaleX;
        result.scaleY = scaleY;
        result.rotation = rotation;
        result.translateX = translateX;
        result.translateY = translateY;
        return result;
    }
}

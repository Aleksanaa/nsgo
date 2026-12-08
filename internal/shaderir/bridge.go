package shaderir

// Bridge uniform names declared by the shader front ends and set by platform
// backends before a program's own uniforms: view size in points, pixels per
// point, and texture sizes in pixels.
const (
	RectSizeUniform   = "__rectSize"
	ScaleUniform      = "__scale"
	ImageSizesUniform = "__imageSizes"
)

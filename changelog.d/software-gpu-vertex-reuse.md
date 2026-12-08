### Changed

- Shade each vertex of an indexed or strip draw once per instance in software GPU rendering and `nsgotest`, reusing it for every triangle that shares it, with the same pixels as before, so 3D meshes render several times faster (#3553).

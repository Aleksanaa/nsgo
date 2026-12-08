package playpreflight

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const androidNS = "http://schemas.android.com/apk/res/android"

// resourceIDNames maps Android framework attribute resource IDs (android.R.attr.*)
// to their attribute names when a protobuf attribute omits its string name.
var resourceIDNames = map[uint32]string{
	0x01010000: "theme",
	0x01010001: "label",
	0x01010002: "icon",
	0x01010003: "name",
	0x01010006: "permission",
	0x0101000f: "debuggable",
	0x01010010: "exported",
	0x01010024: "value",
	0x0101020c: "minSdkVersion",
	0x0101021b: "versionCode",
	0x0101021c: "versionName",
	0x01010270: "targetSdkVersion",
	0x01010272: "testOnly",
	0x01010281: "allowBackup",
	0x0101028e: "required",
	0x010104ea: "extractNativeLibs",
	0x010104ec: "usesCleartextTraffic",
	0x01010599: "foregroundServiceType",
	0x010106ba: "pageSizeCompat",
}

type pbField struct {
	tag    uint64
	data   []byte
	number uint64
}

type pbFields []pbField

func (fs pbFields) lastBytes(fieldNum uint64) ([]byte, bool) {
	want := fieldNum<<3 | 2
	for _, f := range slices.Backward(fs) {
		if f.tag == want {
			return f.data, true
		}
	}
	return nil, false
}

func (fs pbFields) lastVarint(fieldNum uint64) (uint64, bool) {
	want := fieldNum << 3
	for _, f := range slices.Backward(fs) {
		if f.tag == want {
			return f.number, true
		}
	}
	return 0, false
}

func parsePBFields(data []byte) (pbFields, error) {
	var fields pbFields
	invalid := errors.New("malformed protobuf in bundle manifest")
	for len(data) > 0 {
		tag, n := binary.Uvarint(data)
		if n <= 0 || tag>>3 == 0 {
			return nil, invalid
		}
		data = data[n:]
		f := pbField{tag: tag}
		var size uint64
		switch tag & 7 {
		case 0, 2:
			val, n := binary.Uvarint(data)
			if n <= 0 {
				return nil, invalid
			}
			data = data[n:]
			if tag&7 == 2 {
				size = val
			} else {
				f.number = val
			}
		case 1:
			size = 8
		case 5:
			size = 4
		default:
			return nil, invalid
		}
		if size > uint64(len(data)) {
			return nil, invalid
		}
		f.data, data = data[:size], data[size:]
		fields = append(fields, f)
	}
	return fields, nil
}

type xmlAttr struct {
	namespace  string
	name       string
	value      string
	resourceID uint32
	hasValue   bool
	compiled   string
	hasComp    bool
}

type xmlElem struct {
	namespace string
	name      string
	attrs     []xmlAttr
	children  []xmlElem
}

// DecodeManifest decodes an AAPT2 protobuf-encoded AndroidManifest.xml.
func DecodeManifest(data []byte) (Manifest, error) {
	root, err := decodeManifestElement(data)
	if err != nil {
		return Manifest{}, err
	}
	return extractManifest(root), nil
}

// IsInstallTimeModule reports whether a non-base AAB module manifest installs with
// the app on first download (mirroring bundletool's getModuleDeliveryType).
func IsInstallTimeModule(data []byte) (bool, error) {
	root, err := decodeManifestElement(data)
	if err != nil {
		return true, err
	}
	mods := childrenNamed(root, "module")
	if len(mods) == 0 {
		return true, nil
	}
	mod := mods[0]
	if deliveries := childrenNamed(mod, "delivery"); len(deliveries) > 0 {
		return len(childrenNamed(deliveries[0], "install-time")) > 0, nil
	}
	return !attrBool(mod.attrs, "onDemand", false), nil
}

func decodeManifestElement(data []byte) (xmlElem, error) {
	node, err := parsePBFields(data)
	if err != nil {
		return xmlElem{}, err
	}
	elemBytes, ok := node.lastBytes(1)
	if !ok {
		return xmlElem{}, errors.New("invalid AAB manifest: root node has no element")
	}
	root, err := decodeXMLElement(elemBytes, 0)
	if err != nil {
		return xmlElem{}, err
	}
	if root.name != "manifest" {
		return xmlElem{}, fmt.Errorf("invalid AAB manifest: root element is <%s>, want <manifest>", root.name)
	}
	return root, nil
}

const maxXMLDepth = 64

func decodeXMLElement(data []byte, depth int) (xmlElem, error) {
	if depth > maxXMLDepth {
		return xmlElem{}, errors.New("manifest XML nesting exceeds limit")
	}
	fields, err := parsePBFields(data)
	if err != nil {
		return xmlElem{}, err
	}
	var el xmlElem
	if ns, ok := fields.lastBytes(2); ok {
		el.namespace = string(ns)
	}
	if name, ok := fields.lastBytes(3); ok {
		el.name = string(name)
	}
	for _, f := range fields {
		switch f.tag {
		case 4<<3 | 2: // XmlElement.attribute
			attr, err := decodeXMLAttr(f.data)
			if err != nil {
				return xmlElem{}, err
			}
			el.attrs = append(el.attrs, attr)
		case 5<<3 | 2: // XmlElement.child (XmlNode)
			childNode, err := parsePBFields(f.data)
			if err != nil {
				return xmlElem{}, err
			}
			if childElemBytes, ok := childNode.lastBytes(1); ok {
				child, err := decodeXMLElement(childElemBytes, depth+1)
				if err != nil {
					return xmlElem{}, err
				}
				el.children = append(el.children, child)
			}
		}
	}
	return el, nil
}

func decodeXMLAttr(data []byte) (xmlAttr, error) {
	fields, err := parsePBFields(data)
	if err != nil {
		return xmlAttr{}, err
	}
	var a xmlAttr
	if ns, ok := fields.lastBytes(1); ok {
		a.namespace = string(ns)
	}
	if name, ok := fields.lastBytes(2); ok {
		a.name = string(name)
	}
	if val, ok := fields.lastBytes(3); ok {
		a.value = string(val)
		a.hasValue = true
	}
	if rid, ok := fields.lastVarint(5); ok {
		a.resourceID = uint32(rid)
	}
	if itemBytes, ok := fields.lastBytes(6); ok {
		if compiled, ok, err := decodeCompiledItem(itemBytes); err != nil {
			return xmlAttr{}, err
		} else if ok {
			a.compiled = compiled
			a.hasComp = true
		}
	}
	return a, nil
}

func decodeCompiledItem(data []byte) (string, bool, error) {
	item, err := parsePBFields(data)
	if err != nil {
		return "", false, err
	}
	// Item.str (field 2) or Item.raw_str (field 3) -> String.value (field 1).
	for _, fieldNum := range []uint64{2, 3} {
		if strBytes, ok := item.lastBytes(fieldNum); ok {
			s, err := parsePBFields(strBytes)
			if err != nil {
				return "", false, err
			}
			if val, ok := s.lastBytes(1); ok {
				return string(val), true, nil
			}
		}
	}
	// Item.ref (field 1) -> Reference.name (field 3).
	if refBytes, ok := item.lastBytes(1); ok {
		ref, err := parsePBFields(refBytes)
		if err != nil {
			return "", false, err
		}
		if name, ok := ref.lastBytes(3); ok && len(name) > 0 {
			return string(name), true, nil
		}
	}
	// Item.prim (field 7) -> Primitive.
	if primBytes, ok := item.lastBytes(7); ok {
		prim, err := parsePBFields(primBytes)
		if err != nil {
			return "", false, err
		}
		if b, ok := prim.lastVarint(8); ok { // boolean_value
			if b != 0 {
				return "true", true, nil
			}
			return "false", true, nil
		}
		if n, ok := prim.lastVarint(6); ok { // int_decimal_value (int32)
			return strconv.FormatInt(int64(int32(n)), 10), true, nil
		}
		if n, ok := prim.lastVarint(7); ok { // int_hexadecimal_value (uint32)
			return strconv.FormatUint(uint64(uint32(n)), 10), true, nil
		}
	}
	return "", false, nil
}

func findAttr(attrs []xmlAttr, name string) (string, bool) {
	for _, a := range attrs {
		if a.name != name && resourceIDNames[a.resourceID] != name {
			continue
		}
		if a.hasValue && a.value != "" {
			return a.value, true
		}
		if a.hasComp {
			return a.compiled, true
		}
		if a.hasValue {
			return a.value, true
		}
		return "", true
	}
	return "", false
}

func findUnqualifiedAttr(attrs []xmlAttr, name string) (string, bool) {
	for _, a := range attrs {
		if a.namespace == "" && a.name == name {
			if a.hasValue && a.value != "" {
				return a.value, true
			}
			if a.hasComp {
				return a.compiled, true
			}
			return a.value, true
		}
	}
	return "", false
}

func attrBool(attrs []xmlAttr, name string, fallback bool) bool {
	val, ok := findAttr(attrs, name)
	if !ok {
		return fallback
	}
	return val == "true" || val == "1"
}

func attrInt(attrs []xmlAttr, name string, fallback int64) int64 {
	val, ok := findAttr(attrs, name)
	if !ok {
		return fallback
	}
	if strings.HasPrefix(val, "0x") || strings.HasPrefix(val, "0X") {
		if n, err := strconv.ParseInt(val[2:], 16, 64); err == nil {
			return n
		}
	}
	if n, err := strconv.ParseInt(val, 10, 64); err == nil {
		return n
	}
	return fallback
}

func childrenNamed(el xmlElem, name string) []xmlElem {
	var out []xmlElem
	for _, c := range el.children {
		if c.name == name {
			out = append(out, c)
		}
	}
	return out
}

func extractManifest(root xmlElem) Manifest {
	pkg, _ := findUnqualifiedAttr(root.attrs, "package")
	versionCode := attrInt(root.attrs, "versionCode", 0)
	versionName, _ := findAttr(root.attrs, "versionName")

	minSDK := 1
	targetSDK := 1
	if sdks := childrenNamed(root, "uses-sdk"); len(sdks) > 0 {
		minSDK = int(attrInt(sdks[0].attrs, "minSdkVersion", 1))
		targetSDK = int(attrInt(sdks[0].attrs, "targetSdkVersion", int64(minSDK)))
	}

	var perms []string
	for _, p := range childrenNamed(root, "uses-permission") {
		if name, ok := findAttr(p.attrs, "name"); ok && name != "" {
			perms = append(perms, name)
		}
	}

	var features []Feature
	for _, f := range childrenNamed(root, "uses-feature") {
		name, _ := findAttr(f.attrs, "name")
		features = append(features, Feature{
			Name:     name,
			Required: attrBool(f.attrs, "required", true),
		})
	}

	m := Manifest{
		Package:           pkg,
		VersionCode:       versionCode,
		VersionName:       versionName,
		MinSDK:            minSDK,
		TargetSDK:         targetSDK,
		ExtractNativeLibs: true,
		// Android defaults usesCleartextTraffic to false on API 28+ and true below 28.
		UsesCleartextTraffic: targetSDK < 28,
		Permissions:          perms,
		Features:             features,
		MetaData:             map[string]string{},
	}

	if apps := childrenNamed(root, "application"); len(apps) > 0 {
		app := apps[0]
		m.Debuggable = attrBool(app.attrs, "debuggable", false)
		m.TestOnly = attrBool(app.attrs, "testOnly", false)
		m.UsesCleartextTraffic = attrBool(app.attrs, "usesCleartextTraffic", targetSDK < 28)
		m.ExtractNativeLibs = attrBool(app.attrs, "extractNativeLibs", true)
		m.PageSizeCompat = attrBool(app.attrs, "pageSizeCompat", false)

		m.Activities = extractComponents(app, "activity")
		m.Services = extractComponents(app, "service")
		m.Receivers = extractComponents(app, "receiver")
		m.Providers = extractComponents(app, "provider")

		for _, md := range childrenNamed(app, "meta-data") {
			name, okName := findAttr(md.attrs, "name")
			val, okVal := findAttr(md.attrs, "value")
			if okName && name != "" && okVal {
				m.MetaData[name] = val
			}
		}
	}
	return m
}

func extractComponents(app xmlElem, tag string) []Component {
	elems := childrenNamed(app, tag)
	if len(elems) == 0 {
		return nil
	}
	out := make([]Component, 0, len(elems))
	for _, el := range elems {
		name, _ := findAttr(el.attrs, "name")
		perm, _ := findAttr(el.attrs, "permission")
		var exported *bool
		if raw, ok := findAttr(el.attrs, "exported"); ok {
			b := raw == "true" || raw == "1"
			exported = &b
		}
		var fgsType string
		if tag == "service" {
			fgsType, _ = findAttr(el.attrs, "foregroundServiceType")
		}
		filters := childrenNamed(el, "intent-filter")
		var actions, categories []string
		for _, f := range filters {
			for _, act := range childrenNamed(f, "action") {
				if n, ok := findAttr(act.attrs, "name"); ok && n != "" {
					actions = append(actions, n)
				}
			}
			for _, cat := range childrenNamed(f, "category") {
				if n, ok := findAttr(cat.attrs, "name"); ok && n != "" {
					categories = append(categories, n)
				}
			}
		}
		out = append(out, Component{
			Kind:                  tag,
			Name:                  name,
			Exported:              exported,
			Permission:            perm,
			ForegroundServiceType: fgsType,
			HasIntentFilter:       len(filters) > 0,
			IntentActions:         actions,
			IntentCategories:      categories,
		})
	}
	return out
}

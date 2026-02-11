package tex

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
)

// eVariantType defines all supported data types in DAVA KeyedArchive format (DAVA v35)
type eVariantType uint8

const (
	TYPE_NONE eVariantType = iota
	TYPE_BOOLEAN
	TYPE_INT32
	TYPE_FLOAT
	TYPE_STRING
	TYPE_WIDE_STRING
	TYPE_BYTE_ARRAY
	TYPE_UINT32
	TYPE_KEYED_ARCHIVE
	TYPE_INT64
	TYPE_UINT64
	TYPE_VECTOR2     // 2x float32 = 8 bytes
	TYPE_VECTOR3     // 3x float32 = 12 bytes
	TYPE_VECTOR4     // 4x float32 = 16 bytes
	TYPE_MATRIX2     // 2x2 matrix = 4x float32 = 16 bytes
	TYPE_MATRIX3     // 3x3 matrix = 9x float32 = 36 bytes
	TYPE_MATRIX4     // 4x4 matrix = 16x float32 = 64 bytes
	TYPE_COLOR       // RGBA = 4 bytes
	TYPE_FASTNAME    // String-like, 4 bytes length + data
	TYPE_AABBOX3     // 2x Vector3 = 24 bytes
	TYPE_FILEPATH    // String-like, 4 bytes length + data
	TYPE_FLOAT64     // 8 bytes
	TYPE_INT8        // 1 byte
	TYPE_UINT8       // 1 byte
	TYPE_INT16       // 2 bytes
	TYPE_UINT16      // 2 bytes
	TYPE_UNKNOWN1    // Reserved
	TYPE_LIST        // Reserved
)

// Vector2 represents a 2D vector (2x float32)
type Vector2 struct {
	X, Y float32
}

// Vector3 represents a 3D vector (3x float32)
type Vector3 struct {
	X, Y, Z float32
}

// Vector4 represents a 4D vector (4x float32)
type Vector4 struct {
	X, Y, Z, W float32
}

// Matrix2 represents a 2x2 matrix (4x float32 in row-major order)
type Matrix2 struct {
	Data [4]float32
}

// Matrix3 represents a 3x3 matrix (9x float32 in row-major order)
type Matrix3 struct {
	Data [9]float32
}

// Matrix4 represents a 4x4 matrix (16x float32 in row-major order)
type Matrix4 struct {
	Data [16]float32
}

// Color represents RGBA color (4 bytes: R, G, B, A)
type Color struct {
	R, G, B, A uint8
}

// AABBox3 represents an axis-aligned bounding box in 3D (2x Vector3 = min + max)
type AABBox3 struct {
	Min, Max Vector3
}

// KeyedArchive is DAVA v35 compatible binary format for storing type-tagged key-value pairs
// Format: [Magic: 'K','A' (2 bytes)] [Version: uint16 LE] [Count: uint32 LE] [Items...]
type KeyedArchive struct {
	Data map[string]interface{}
}

// NewKeyedArchive creates a new empty KeyedArchive
func NewKeyedArchive() *KeyedArchive {
	return &KeyedArchive{
		Data: make(map[string]interface{}),
	}
}

// ParseBinary reads a KeyedArchive from binary data following DAVA v35 format
func ParseBinary(data []byte) (*KeyedArchive, error) {
	ka := &KeyedArchive{
		Data: make(map[string]interface{}),
	}

	reader := bytes.NewReader(data)

	// Read header: 2 bytes for 'K' and 'A'
	header := make([]byte, 2)
	if _, err := io.ReadFull(reader, header); err != nil {
		return nil, fmt.Errorf("failed to read magic header: %w", err)
	}

	if header[0] != 'K' || header[1] != 'A' {
		return nil, fmt.Errorf("invalid magic header: expected [K,A], got [%c,%c]", header[0], header[1])
	}

	// Read version: 2 bytes (little-endian uint16)
	var version uint16
	if err := binary.Read(reader, binary.LittleEndian, &version); err != nil {
		return nil, fmt.Errorf("failed to read version: %w", err)
	}

	if version != 1 {
		return nil, fmt.Errorf("unsupported archive version: %d (only version 1 is supported)", version)
	}

	// Read item count: 4 bytes (little-endian uint32)
	var itemCount uint32
	if err := binary.Read(reader, binary.LittleEndian, &itemCount); err != nil {
		return nil, fmt.Errorf("failed to read item count: %w", err)
	}

	// Read items (key-value pairs)
	for i := uint32(0); i < itemCount; i++ {
		// Read key (as VariantType, expects TYPE_STRING)
		keyVal, err := readVariantValue(reader)
		if err != nil {
			return nil, fmt.Errorf("failed to read key %d: %w", i, err)
		}

		// Verify key is a string
		keyStr, ok := keyVal.(string)
		if !ok {
			return nil, fmt.Errorf("key %d must be string type", i)
		}

		// Read value (any VariantType)
		valData, err := readVariantValue(reader)
		if err != nil {
			return nil, fmt.Errorf("failed to read value for key '%s': %w", keyStr, err)
		}

		ka.Data[keyStr] = valData
	}

	return ka, nil
}

// readVariantValue reads a single variant value with type tag from reader
// Binary format: [Type: 1 byte] [Data: variable size]
func readVariantValue(reader io.Reader) (interface{}, error) {
	// Read type byte
	typeBuf := make([]byte, 1)
	if _, err := io.ReadFull(reader, typeBuf); err != nil {
		return nil, fmt.Errorf("failed to read type: %w", err)
	}

	varType := eVariantType(typeBuf[0])

	switch varType {
	case TYPE_BOOLEAN:
		buf := make([]byte, 1)
		if _, err := io.ReadFull(reader, buf); err != nil {
			return nil, err
		}
		return buf[0] != 0, nil

	case TYPE_INT8:
		var val int8
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_UINT8:
		var val uint8
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_INT16:
		var val int16
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_UINT16:
		var val uint16
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_INT32:
		var val int32
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_UINT32:
		var val uint32
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_INT64:
		var val int64
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_UINT64:
		var val uint64
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_FLOAT:
		var val float32
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_FLOAT64:
		var val float64
		if err := binary.Read(reader, binary.LittleEndian, &val); err != nil {
			return nil, err
		}
		return val, nil

	case TYPE_STRING, TYPE_FASTNAME:
		// Format: 4-byte length (uint32 LE) + data (NO null terminator)
		var len uint32
		if err := binary.Read(reader, binary.LittleEndian, &len); err != nil {
			return nil, err
		}
		if len > 0 {
			data := make([]byte, len)
			if _, err := io.ReadFull(reader, data); err != nil {
				return nil, err
			}
			return string(data), nil
		}
		return "", nil

	case TYPE_WIDE_STRING:
		// Format: 4-byte char count (uint32 LE) + (count*2) bytes of wchar_t data
		var count uint32
		if err := binary.Read(reader, binary.LittleEndian, &count); err != nil {
			return nil, err
		}
		if count > 0 {
			data := make([]uint16, count)
			if err := binary.Read(reader, binary.LittleEndian, data); err != nil {
				return nil, err
			}
			return data, nil
		}
		return []uint16{}, nil

	case TYPE_BYTE_ARRAY:
		// Format: 4-byte length (uint32 LE) + data
		var len uint32
		if err := binary.Read(reader, binary.LittleEndian, &len); err != nil {
			return nil, err
		}
		if len > 0 {
			data := make([]byte, len)
			if _, err := io.ReadFull(reader, data); err != nil {
				return nil, err
			}
			return data, nil
		}
		return []byte{}, nil

	case TYPE_VECTOR2:
		var vec Vector2
		if err := binary.Read(reader, binary.LittleEndian, &vec); err != nil {
			return nil, err
		}
		return vec, nil

	case TYPE_VECTOR3:
		var vec Vector3
		if err := binary.Read(reader, binary.LittleEndian, &vec); err != nil {
			return nil, err
		}
		return vec, nil

	case TYPE_VECTOR4:
		var vec Vector4
		if err := binary.Read(reader, binary.LittleEndian, &vec); err != nil {
			return nil, err
		}
		return vec, nil

	case TYPE_MATRIX2:
		var mat Matrix2
		if err := binary.Read(reader, binary.LittleEndian, &mat.Data); err != nil {
			return nil, err
		}
		return mat, nil

	case TYPE_MATRIX3:
		var mat Matrix3
		if err := binary.Read(reader, binary.LittleEndian, &mat.Data); err != nil {
			return nil, err
		}
		return mat, nil

	case TYPE_MATRIX4:
		var mat Matrix4
		if err := binary.Read(reader, binary.LittleEndian, &mat.Data); err != nil {
			return nil, err
		}
		return mat, nil

	case TYPE_COLOR:
		var col Color
		if err := binary.Read(reader, binary.LittleEndian, &col); err != nil {
			return nil, err
		}
		return col, nil

	case TYPE_AABBOX3:
		var box AABBox3
		if err := binary.Read(reader, binary.LittleEndian, &box); err != nil {
			return nil, err
		}
		return box, nil

	case TYPE_FILEPATH:
		// Format: 4-byte length (uint32 LE) + path string
		var len uint32
		if err := binary.Read(reader, binary.LittleEndian, &len); err != nil {
			return nil, err
		}
		if len > 0 {
			data := make([]byte, len)
			if _, err := io.ReadFull(reader, data); err != nil {
				return nil, err
			}
			return string(data), nil
		}
		return "", nil

	case TYPE_KEYED_ARCHIVE:
		// Format: 4-byte archive size (uint32 LE) + nested archive binary data
		var len uint32
		if err := binary.Read(reader, binary.LittleEndian, &len); err != nil {
			return nil, err
		}
		if len > 0 {
			archiveData := make([]byte, len)
			if _, err := io.ReadFull(reader, archiveData); err != nil {
				return nil, err
			}
			nestedArch, err := ParseBinary(archiveData)
			if err != nil {
				return nil, fmt.Errorf("failed to parse nested archive: %w", err)
			}
			return nestedArch, nil
		}
		return NewKeyedArchive(), nil

	default:
		return nil, fmt.Errorf("unsupported or unrecognized variant type: %d", varType)
	}
}

// ExportToJSON converts KeyedArchive to JSON, with complex types simplified
func (ka *KeyedArchive) ExportToJSON() ([]byte, error) {
	if ka.Data == nil {
		ka.Data = make(map[string]interface{})
	}

	// Convert complex types to JSON-friendly format
	jsonMap := ka.convertToJSONCompatible(ka.Data)
	return json.MarshalIndent(jsonMap, "", "  ")
}

// convertToJSONCompatible recursively converts DAVA types to JSON-friendly format
func (ka *KeyedArchive) convertToJSONCompatible(data map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range data {
		result[key] = ka.valueToJSONCompatible(value)
	}
	return result
}

// valueToJSONCompatible converts a single value to JSON-compatible format
func (ka *KeyedArchive) valueToJSONCompatible(value interface{}) interface{} {
	switch v := value.(type) {
	case Vector2:
		return map[string]float32{"x": v.X, "y": v.Y}
	case Vector3:
		return map[string]float32{"x": v.X, "y": v.Y, "z": v.Z}
	case Vector4:
		return map[string]float32{"x": v.X, "y": v.Y, "z": v.Z, "w": v.W}
	case Matrix2:
		return v.Data[:]
	case Matrix3:
		return v.Data[:]
	case Matrix4:
		return v.Data[:]
	case Color:
		return map[string]uint8{"r": v.R, "g": v.G, "b": v.B, "a": v.A}
	case AABBox3:
		return map[string]interface{}{
			"min": map[string]float32{"x": v.Min.X, "y": v.Min.Y, "z": v.Min.Z},
			"max": map[string]float32{"x": v.Max.X, "y": v.Max.Y, "z": v.Max.Z},
		}
	case *KeyedArchive:
		return ka.convertToJSONCompatible(v.Data)
	case []byte:
		return fmt.Sprintf("ByteArray[%d bytes]", len(v))
	case []uint16:
		return fmt.Sprintf("WideString[%d chars]", len(v))
	default:
		return value
	}
}

// ExportToYAML converts KeyedArchive to simple YAML format
func (ka *KeyedArchive) ExportToYAML() (string, error) {
	yaml := "# KeyedArchive YAML Export\n"
	for key, value := range ka.Data {
		yaml += fmt.Sprintf("%s: %s\n", key, ka.valueToYAML(value))
	}
	return yaml, nil
}

// valueToYAML converts a value to YAML-friendly string representation
func (ka *KeyedArchive) valueToYAML(value interface{}) string {
	switch v := value.(type) {
	case Vector3:
		return fmt.Sprintf("[%v, %v, %v]", v.X, v.Y, v.Z)
	case Matrix4:
		return fmt.Sprintf("Matrix4(4x4 matrix)")
	case *KeyedArchive:
		return fmt.Sprintf("KeyedArchive(%d keys)", len(v.Data))
	case []byte:
		return fmt.Sprintf("bytes[%d]", len(v))
	default:
		return fmt.Sprintf("%v", value)
	}
}

// ImportFromJSON loads KeyedArchive from JSON (simple format)
func (ka *KeyedArchive) ImportFromJSON(jsonData []byte) error {
	var parsed map[string]interface{}
	if err := json.Unmarshal(jsonData, &parsed); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}
	ka.Data = parsed
	return nil
}

// ReverseEncode converts KeyedArchive back to binary format compatible with DAVA v35
// Output format: [Magic:'KA'] [Version:1] [Count] [Keys] [Values]
func (ka *KeyedArchive) ReverseEncode() ([]byte, error) {
	if ka.Data == nil {
		ka.Data = make(map[string]interface{})
	}

	buffer := bytes.NewBuffer(nil)

	// Write magic header: 'K' 'A'
	if _, err := buffer.Write([]byte{'K', 'A'}); err != nil {
		return nil, fmt.Errorf("failed to write magic header: %w", err)
	}

	// Write version: 1 (uint16 little-endian)
	if err := binary.Write(buffer, binary.LittleEndian, uint16(1)); err != nil {
		return nil, fmt.Errorf("failed to write version: %w", err)
	}

	// Write item count (uint32 little-endian)
	itemCount := uint32(len(ka.Data))
	if err := binary.Write(buffer, binary.LittleEndian, itemCount); err != nil {
		return nil, fmt.Errorf("failed to write item count: %w", err)
	}

	// Write all keys first (as TYPE_STRING variants)
	for key := range ka.Data {
		if err := writeVariantValue(buffer, key, TYPE_STRING); err != nil {
			return nil, fmt.Errorf("failed to write key '%s': %w", key, err)
		}
	}

	// Write all values (with auto type detection)
	for key := range ka.Data {
		value := ka.Data[key]
		if err := writeVariantValueAuto(buffer, value); err != nil {
			return nil, fmt.Errorf("failed to write value for key '%s': %w", key, err)
		}
	}

	return buffer.Bytes(), nil
}

// writeVariantValue writes a variant value with a specific type tag
func writeVariantValue(writer io.Writer, value interface{}, typeTag eVariantType) error {
	// Write type byte
	if err := binary.Write(writer, binary.LittleEndian, byte(typeTag)); err != nil {
		return err
	}

	// Write data based on type
	return writeVariantData(writer, typeTag, value)
}

// writeVariantValueAuto writes a variant value with automatic type detection
func writeVariantValueAuto(writer io.Writer, value interface{}) error {
	typeTag := detectVariantType(value)
	if err := binary.Write(writer, binary.LittleEndian, byte(typeTag)); err != nil {
		return err
	}
	return writeVariantData(writer, typeTag, value)
}

// detectVariantType automatically determines the eVariantType from a Go value
func detectVariantType(value interface{}) eVariantType {
	switch value.(type) {
	case bool:
		return TYPE_BOOLEAN
	case int8:
		return TYPE_INT8
	case uint8:
		return TYPE_UINT8
	case int16:
		return TYPE_INT16
	case uint16:
		return TYPE_UINT16
	case int32:
		return TYPE_INT32
	case uint32:
		return TYPE_UINT32
	case int, int64:
		return TYPE_INT64
	case uint64:
		return TYPE_UINT64
	case float32:
		return TYPE_FLOAT
	case float64:
		return TYPE_FLOAT64
	case string:
		return TYPE_STRING
	case []byte:
		return TYPE_BYTE_ARRAY
	case Vector2:
		return TYPE_VECTOR2
	case Vector3:
		return TYPE_VECTOR3
	case Vector4:
		return TYPE_VECTOR4
	case Matrix2:
		return TYPE_MATRIX2
	case Matrix3:
		return TYPE_MATRIX3
	case Matrix4:
		return TYPE_MATRIX4
	case Color:
		return TYPE_COLOR
	case AABBox3:
		return TYPE_AABBOX3
	case *KeyedArchive:
		return TYPE_KEYED_ARCHIVE
	default:
		return TYPE_NONE
	}
}

// writeVariantData writes the raw data for a variant type
func writeVariantData(writer io.Writer, typeTag eVariantType, value interface{}) error {
	switch typeTag {
	case TYPE_BOOLEAN:
		boolVal := false
		if b, ok := value.(bool); ok {
			boolVal = b
		}
		var byteVal byte
		if boolVal {
			byteVal = 1
		}
		return binary.Write(writer, binary.LittleEndian, byteVal)

	case TYPE_INT8:
		return binary.Write(writer, binary.LittleEndian, value.(int8))

	case TYPE_UINT8:
		return binary.Write(writer, binary.LittleEndian, value.(uint8))

	case TYPE_INT16:
		return binary.Write(writer, binary.LittleEndian, value.(int16))

	case TYPE_UINT16:
		return binary.Write(writer, binary.LittleEndian, value.(uint16))

	case TYPE_INT32:
		return binary.Write(writer, binary.LittleEndian, value.(int32))

	case TYPE_UINT32:
		return binary.Write(writer, binary.LittleEndian, value.(uint32))

	case TYPE_INT64:
		return binary.Write(writer, binary.LittleEndian, value.(int64))

	case TYPE_UINT64:
		return binary.Write(writer, binary.LittleEndian, value.(uint64))

	case TYPE_FLOAT:
		return binary.Write(writer, binary.LittleEndian, value.(float32))

	case TYPE_FLOAT64:
		return binary.Write(writer, binary.LittleEndian, value.(float64))

	case TYPE_STRING, TYPE_FASTNAME:
		str := value.(string)
		if err := binary.Write(writer, binary.LittleEndian, uint32(len(str))); err != nil {
			return err
		}
		if len(str) > 0 {
			_, err := writer.Write([]byte(str))
			return err
		}
		return nil

	case TYPE_BYTE_ARRAY:
		data := value.([]byte)
		if err := binary.Write(writer, binary.LittleEndian, uint32(len(data))); err != nil {
			return err
		}
		if len(data) > 0 {
			_, err := writer.Write(data)
			return err
		}
		return nil

	case TYPE_VECTOR2:
		return binary.Write(writer, binary.LittleEndian, value.(Vector2))

	case TYPE_VECTOR3:
		return binary.Write(writer, binary.LittleEndian, value.(Vector3))

	case TYPE_VECTOR4:
		return binary.Write(writer, binary.LittleEndian, value.(Vector4))

	case TYPE_MATRIX2:
		mat := value.(Matrix2)
		return binary.Write(writer, binary.LittleEndian, mat.Data[:])

	case TYPE_MATRIX3:
		mat := value.(Matrix3)
		return binary.Write(writer, binary.LittleEndian, mat.Data[:])

	case TYPE_MATRIX4:
		mat := value.(Matrix4)
		return binary.Write(writer, binary.LittleEndian, mat.Data[:])

	case TYPE_COLOR:
		return binary.Write(writer, binary.LittleEndian, value.(Color))

	case TYPE_AABBOX3:
		return binary.Write(writer, binary.LittleEndian, value.(AABBox3))

	case TYPE_FILEPATH:
		str := value.(string)
		if err := binary.Write(writer, binary.LittleEndian, uint32(len(str))); err != nil {
			return err
		}
		if len(str) > 0 {
			_, err := writer.Write([]byte(str))
			return err
		}
		return nil

	case TYPE_KEYED_ARCHIVE:
		archive := value.(*KeyedArchive)
		archiveData, err := archive.ReverseEncode()
		if err != nil {
			return fmt.Errorf("failed to encode nested archive: %w", err)
		}
		if err := binary.Write(writer, binary.LittleEndian, uint32(len(archiveData))); err != nil {
			return err
		}
		_, err = writer.Write(archiveData)
		return err

	default:
		return fmt.Errorf("unsupported type for encoding: %d", typeTag)
	}
}

// --- Convenience Methods ---

// Set stores a value with automatic type detection
func (ka *KeyedArchive) Set(key string, value interface{}) {
	if ka.Data == nil {
		ka.Data = make(map[string]interface{})
	}
	ka.Data[key] = value
}

// Get retrieves a value by key
func (ka *KeyedArchive) Get(key string) (interface{}, bool) {
	val, ok := ka.Data[key]
	return val, ok
}

// GetString gets a value as string
func (ka *KeyedArchive) GetString(key string) (string, error) {
	if val, ok := ka.Data[key]; ok {
		if s, ok := val.(string); ok {
			return s, nil
		}
		return fmt.Sprint(val), nil
	}
	return "", fmt.Errorf("key not found: %s", key)
}

// GetInt gets a value as int32
func (ka *KeyedArchive) GetInt(key string) (int32, error) {
	if val, ok := ka.Data[key]; ok {
		switch v := val.(type) {
		case float64:
			return int32(v), nil
		case int32:
			return v, nil
		case int:
			return int32(v), nil
		}
	}
	return 0, fmt.Errorf("key not found or not int: %s", key)
}

// GetFloat gets a value as float32
func (ka *KeyedArchive) GetFloat(key string) (float32, error) {
	if val, ok := ka.Data[key]; ok {
		switch v := val.(type) {
		case float64:
			return float32(v), nil
		case float32:
			return v, nil
		}
	}
	return 0, fmt.Errorf("key not found or not float: %s", key)
}

// GetVector3 gets a value as Vector3
func (ka *KeyedArchive) GetVector3(key string) (Vector3, error) {
	if val, ok := ka.Data[key]; ok {
		if v, ok := val.(Vector3); ok {
			return v, nil
		}
	}
	return Vector3{}, fmt.Errorf("key not found or not Vector3: %s", key)
}

// GetMatrix4 gets a value as Matrix4
func (ka *KeyedArchive) GetMatrix4(key string) (Matrix4, error) {
	if val, ok := ka.Data[key]; ok {
		if v, ok := val.(Matrix4); ok {
			return v, nil
		}
	}
	return Matrix4{}, fmt.Errorf("key not found or not Matrix4: %s", key)
}

// GetArchive gets a nested KeyedArchive by key
func (ka *KeyedArchive) GetArchive(key string) (*KeyedArchive, error) {
	if val, ok := ka.Data[key]; ok {
		if v, ok := val.(*KeyedArchive); ok {
			return v, nil
		}
	}
	return nil, fmt.Errorf("key not found or not KeyedArchive: %s", key)
}

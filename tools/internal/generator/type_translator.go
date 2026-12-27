/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package generator

type typeTranslator interface {
	hasNoType() bool
	isIntOrString() bool
	isBoolean() bool
	isString() bool
	isInteger() bool
	isNumber() bool
	isFloat() bool
	isArray() bool
	isObject() bool
	hasUnknownFields() bool
	hasProperties() bool
	hasOneOf() bool
	isOneOfArray() bool
	isOneOfBoolean() bool
	isObjectWithAdditionalStringProperties() bool
	isObjectWithAdditionalObjectProperties() bool
	isObjectWithAdditionalArrayProperties() bool
	isArrayWithObjectItems() bool
	additionalPropertiesHaveStringItems() bool
	additionalPropertiesHaveProperties() bool
	additionalPropertiesHaveUnknownFields() bool
	additionalPropertiesHaveAdditionalStringProperties() bool
	additionalPropertiesHaveAdditionalArrayProperties() bool
	additionalPropertiesHaveAdditionalPropertiesWithStringItems() bool
	itemsHaveUnknownFields() bool
	itemsHaveAdditionalStringProperties() bool
	// itemsType, additionalPropertiesType and additionalPropertiesItemsType return the type of the nested schema, or an
	// empty string when the schema is absent, has no single type or is an int-or-string.
	itemsType() string
	additionalPropertiesType() string
	additionalPropertiesItemsType() string
}

func translateTypeWith(translator typeTranslator, terraformResourceName string, propPath string) (attributeType string, valueType string, elementType string, goType string, customType string) {
	if cts, ok := customTypes[terraformResourceName]; ok {
		if ct, ok := cts[propPath]; ok {
			attributeType = ct.attributeType
			valueType = ct.valueType
			elementType = ct.elementType
			goType = ct.goType
			customType = ct.customType
			return
		}
	}

	if translator.isBoolean() {
		//attributeType = "types.BoolType"
		attributeType = "schema.BoolAttribute"
		elementType = ""
		valueType = "types.Bool"
		goType = "bool"
		customType = ""
		return
	}
	if translator.isInteger() {
		//attributeType = "types.Int64Type"
		attributeType = "schema.Int64Attribute"
		elementType = ""
		valueType = "types.Int64"
		goType = "int64"
		customType = ""
		return
	}
	if translator.isIntOrString() {
		//attributeType = "types.StringType"
		attributeType = "schema.StringAttribute"
		elementType = ""
		valueType = "types.String"
		goType = "utilities.IntOrString"
		customType = ""
		return
	}
	if translator.isString() {
		//attributeType = "types.StringType"
		attributeType = "schema.StringAttribute"
		elementType = ""
		valueType = "types.String"
		goType = "string"
		customType = ""
		return
	}
	if translator.isNumber() {
		if translator.isFloat() {
			//attributeType = "types.Float64Type"
			attributeType = "schema.Float64Attribute"
			elementType = ""
			valueType = "types.Float64"
			goType = "float64"
			customType = ""
			return
		}
		//attributeType = "types.NumberType"
		//attributeType = "schema.NumberAttribute" // TODO: add support for big.Float
		attributeType = "schema.Float64Attribute"
		elementType = ""
		valueType = "types.Float64"
		goType = "float64"
		customType = ""
		return
	}
	if translator.hasUnknownFields() {
		if translator.hasProperties() {
			//attributeType = "types.ObjectType"
			attributeType = "schema.SingleNestedAttribute"
			elementType = ""
			valueType = "types.Object"
			goType = "struct"
			customType = ""
			return
		}
		//attributeType = "types.MapType{ElemType: types.StringType}"
		attributeType = "schema.MapAttribute"
		elementType = "types.StringType"
		valueType = "types.Map"
		goType = "map[string]string"
		customType = ""
		return
	}
	if translator.hasNoType() && translator.hasProperties() {
		attributeType = "schema.SingleNestedAttribute"
		elementType = ""
		valueType = "types.Object"
		goType = "struct"
		customType = ""
		return
	}
	if translator.hasOneOf() {
		if translator.isOneOfArray() {
			//attributeType = "types.ListType{ElemType: types.StringType}"
			attributeType = "schema.ListAttribute"
			elementType = "types.StringType"
			valueType = "types.List"
			goType = "[]string"
			customType = ""
			return
		}
		if translator.isOneOfBoolean() {
			//attributeType = "types.BoolType"
			attributeType = "schema.BoolAttribute"
			elementType = ""
			valueType = "types.Bool"
			goType = "bool"
			customType = ""
			return
		}
	}
	if translator.isObjectWithAdditionalStringProperties() {
		//attributeType = "types.MapType{ElemType: types.StringType}"
		attributeType = "schema.MapAttribute"
		elementType = "types.StringType"
		valueType = "types.Map"
		goType = "map[string]string"
		customType = ""
		return
	}
	if translator.isObject() {
		if element, goElement, ok := scalarElementType(translator.additionalPropertiesType()); ok {
			attributeType = "schema.MapAttribute"
			elementType = element
			valueType = "types.Map"
			goType = "map[string]" + goElement
			customType = ""
			return
		}
	}
	if translator.isObjectWithAdditionalObjectProperties() {
		if translator.additionalPropertiesHaveAdditionalStringProperties() {
			//attributeType = "types.MapType{ElemType: types.MapType{ElemType: types.StringType}}"
			attributeType = "schema.MapAttribute"
			elementType = "types.MapType{ElemType: types.StringType}"
			valueType = "types.Map"
			goType = "map[string]map[string]string"
			customType = ""
			return
		}
		if translator.additionalPropertiesHaveAdditionalArrayProperties() {
			if translator.additionalPropertiesHaveAdditionalPropertiesWithStringItems() {
				//attributeType = "types.MapType{ElemType: types.MapType{ElemType: types.ListType{ElemType: types.StringType}}}"
				attributeType = "schema.MapAttribute"
				elementType = "types.MapType{ElemType: types.ListType{ElemType: types.StringType}}"
				valueType = "types.Map"
				goType = "map[string]map[string][]string"
				customType = ""
				return
			}
		}
		if translator.additionalPropertiesHaveUnknownFields() {
			if !translator.additionalPropertiesHaveProperties() {
				//attributeType = "types.MapType{ElemType: types.StringType}"
				attributeType = "schema.MapAttribute"
				elementType = "types.StringType"
				valueType = "types.Map"
				goType = "map[string]string"
				customType = ""
				return
			}
		}
		//attributeType = "types.ObjectType"
		attributeType = "schema.SingleNestedAttribute"
		elementType = ""
		valueType = "types.Object"
		goType = "struct"
		customType = ""
		return
	}
	if translator.isObjectWithAdditionalArrayProperties() {
		if translator.additionalPropertiesHaveStringItems() {
			//attributeType = "types.MapType{ElemType: types.ListType{ElemType: types.StringType}}"
			attributeType = "schema.MapAttribute"
			elementType = "types.ListType{ElemType: types.StringType}"
			valueType = "types.Map"
			goType = "map[string][]string"
			customType = ""
			return
		}
		if element, goElement, ok := scalarElementType(translator.additionalPropertiesItemsType()); ok {
			attributeType = "schema.MapAttribute"
			elementType = "types.ListType{ElemType: " + element + "}"
			valueType = "types.Map"
			goType = "map[string][]" + goElement
			customType = ""
			return
		}
	}
	if translator.isArray() {
		if translator.isArrayWithObjectItems() {
			if translator.itemsHaveUnknownFields() {
				//attributeType = "types.ListType{ElemType: types.MapType{ElemType: types.StringType}}"
				attributeType = "schema.ListAttribute"
				elementType = "types.MapType{ElemType: types.StringType}"
				valueType = "types.List"
				goType = "[]map[string]string"
				customType = ""
				return
			}
			if translator.itemsHaveAdditionalStringProperties() {
				//attributeType = "types.ListType{ElemType: types.MapType{ElemType: types.StringType}}"
				attributeType = "schema.ListAttribute"
				elementType = "types.MapType{ElemType: types.StringType}"
				valueType = "types.List"
				goType = "[]map[string]string"
				customType = ""
				return
			}
			//attributeType = "types.ListType{ElemType: types.ObjectType}"
			attributeType = "schema.ListNestedAttribute"
			elementType = ""
			valueType = "types.List"
			goType = "[]struct"
			customType = ""
			return
		}
		if element, goElement, ok := scalarElementType(translator.itemsType()); ok {
			attributeType = "schema.ListAttribute"
			elementType = element
			valueType = "types.List"
			goType = "[]" + goElement
			customType = ""
			return
		}
		//attributeType = "types.ListType{ElemType: types.StringType}"
		attributeType = "schema.ListAttribute"
		elementType = "types.StringType"
		valueType = "types.List"
		goType = "[]string"
		customType = ""
		return
	}

	if translator.isObject() {
		if translator.hasProperties() {
			//attributeType = "types.ObjectType"
			attributeType = "schema.SingleNestedAttribute"
			elementType = ""
			valueType = "types.Object"
			goType = "struct"
			customType = ""
			return
		}
		//attributeType = "types.MapType{ElemType: types.StringType}"
		attributeType = "schema.MapAttribute"
		elementType = "types.StringType"
		valueType = "types.Map"
		goType = "map[string]string"
		customType = ""
		return
	}

	attributeType = "UNKNOWN"
	elementType = "UNKNOWN"
	valueType = "UNKNOWN"
	goType = "UNKNOWN"
	customType = "UNKNOWN"
	return
}

// scalarElementType maps the schema type of a list item or map value to its Terraform element type and Go type. It
// reports false for types that are not an integer, number or boolean.
func scalarElementType(schemaType string) (elementType string, goType string, ok bool) {
	switch schemaType {
	case "integer":
		return "types.Int64Type", "int64", true
	case "number":
		return "types.Float64Type", "float64", true
	case "boolean":
		return "types.BoolType", "bool", true
	default:
		return "", "", false
	}
}

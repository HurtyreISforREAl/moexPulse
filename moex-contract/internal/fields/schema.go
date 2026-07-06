package fields

import (
	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
)

type FieldType string

const (
	FieldTypeDate FieldType = "DATE"
	FieldTypeNumber FieldType = "NUMBER"
	FieldTypeVarchar FieldType = "VARCHAR"
	FieldTypeBool FieldType = "BOOL"
)

const (
	FilledByParticipant = "participant" 
	FilledBySystem      = "system"     
)

const (
	BlockApplicant = "1. Данные заявителя"
	BlockDelivery  = "2. Основные условия поставки"
	BlockContract  = "3. Договор и доп. соглашения"
	BlockProduction = "4. Место производства товара"
	BlockShipment  = "5. Место отгрузки товара"
	BlockExtra     = "6. Дополнительные параметры"
)

type FieldDef struct {
	Name string
	Type FieldType
	Kind contractv1.FieldKind
	Required bool
	FilledBy string
	FormBlock string
}

// Schema — каталог всех полей внебиржевого договора
var Schema = []FieldDef{
	{Name: "TRANSPORT_INCLUDED_PLACE_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "TRANSPORT_INCLUDED_PLACE_TYPE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "AGREEMENT_START_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "CONTRACT_START_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "UPDATEDT", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "CALCULATION_TYPE", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledBySystem},
	{Name: "CALCULATION_TYPE_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "STATUS_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledBySystem},
	{Name: "PARENT_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "STATUS", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "ISSUE_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "CONTRACT_NUMBER", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "CONTRACT_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "PRICE_DETERMINING_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "AGREEMENT_NUMBER", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "AGREEMENT_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "TRANS_COST_FROM_MFC", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "TRANS_COST_FROM_SHIP", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "DELIVERY_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "IS_PRICE_NDS", Type: FieldTypeBool, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "IS_EXPORT_DELIVERY_FLAG", Type: FieldTypeBool, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockApplicant},
	{Name: "IS_INTERDEPENDENCE_FLAG", Type: FieldTypeBool, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "IS_AFFILIATION_FLAG", Type: FieldTypeBool, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "IS_PRICE_TRANSPORTATION_COSTS", Type: FieldTypeBool, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "PROTEIN_PERCENTAGE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "GLUTEN_PERCENTAGE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "REPORT_UPDATE_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "IS_SYNCHRONIZATION", Type: FieldTypeBool, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "HARVEST_YEAR", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "REPORT_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "DELIVERY_ZIP_CODE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockDelivery},
	{Name: "DELIVERY_RF_SUBJECT_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "DELIVERY_RF_SUBJECT_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockDelivery},
	{Name: "DELIVERY_ADDRESS", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockDelivery},
	{Name: "DELIVERY_FULL_ADDRESS", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "MANUFACTURER_ZIP_CODE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockProduction},
	{Name: "MANUFACTURER_RF_SUBJECT_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "MANUFACTURER_RF_SUBJECT_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockProduction},
	{Name: "MANUFACTURER_ADDRESS", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockProduction},
	{Name: "MANUFACTURER_FULL_ADDRESS", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "SHIPMENT_ZIP_CODE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockShipment},
	{Name: "SHIPMENT_RF_SUBJECT_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "SHIPMENT_RF_SUBJECT_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockShipment},
	{Name: "SHIPMENT_ADDRESS", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockShipment},
	{Name: "SHIPMENT_FULL_ADDRESS", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "USER_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "FAMILY_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "CHANGED_USER_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "CHANGED_FAMILY_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledBySystem},
	{Name: "CHANGED_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "DELIVERY_TYPE_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "DELIVERY_TYPE_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockDelivery},
	{Name: "DELIVERY_METHOD_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "DELIVERY_METHOD_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "DELIVERY_COUNTRY_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "DELIVERY_COUNTRY_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "MANUFACTURER_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockApplicant},
	{Name: "MANUFACTURER_INN", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockApplicant},
	{Name: "PURCHASER_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockApplicant},
	{Name: "PURCHASER_INN", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockApplicant},
	{Name: "TERMINATION_REPORT_NUMBER", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "TERMINATION_REPORT_DATE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "TERMINATION_DATE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "TERMINATION_NUMBER", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "TERMINATION_REPORT_ID", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "ORGANIZATION_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "ORGANIZATION_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockApplicant},
	{Name: "ORGANIZATION_INN", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockApplicant},
	{Name: "PRODUCT_TYPE_ID", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "PRODUCT_TYPE_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "AMOUNT", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "PRICE", Type: FieldTypeNumber, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "DESCRIPTION", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "OWNER_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "OWNER_INN", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "ORIGIN_GOODS_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "ORIGIN_GOODS_ID", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "CURRENCY_CODE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledBySystem},
	{Name: "CURRENCY_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockContract},
	{Name: "CURRENCY_ID", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "PORT_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockDelivery},
	{Name: "PORT_ID", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "BASIS_TYPE_NAME", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_REFERENCE, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockDelivery},
	{Name: "BASIS_TYPE_ID", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "SHIPMENT_PLACE_TYPE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockShipment},
	{Name: "SHIPMENT_FACT_DATE", Type: FieldTypeDate, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "PRODUCTION_PLACE_TYPE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockProduction},
	{Name: "IS_DUBIOUS_DEAL", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledBySystem},
	{Name: "PRODUCT_BASIS_PRICE", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: true, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "NORMATIVE_ACT_REQUISITES", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
	{Name: "IS_PREFERENTIAL_PRICING", Type: FieldTypeVarchar, Kind: contractv1.FieldKind_FIELD_KIND_FREE_TEXT, Required: false, FilledBy: FilledByParticipant, FormBlock: BlockExtra},
}

var schemaIndex map[string]FieldDef

func init() {
	schemaIndex = make(map[string]FieldDef, len(Schema))
	for _, fd := range Schema {
		schemaIndex[fd.Name] = fd
	}
}

func Lookup(name string) (FieldDef, bool) {
	fd, ok := schemaIndex[name]
	return fd, ok
}


func Enrich(fields map[string]*contractv1.FieldValue) map[string]*contractv1.FieldValue {
	result := make(map[string]*contractv1.FieldValue, 55)

	for _, fd := range Schema {
		if fd.FilledBy != FilledByParticipant {
			continue
		}
		fv, exists := fields[fd.Name]
		if !exists {
			result[fd.Name] = &contractv1.FieldValue{
				Value:      "",
				Confidence: 0,
				Kind:       fd.Kind,
				Required:   fd.Required,
			}
			continue
		}
		fv.Kind = fd.Kind
		fv.Required = fd.Required
		if fd.Kind == contractv1.FieldKind_FIELD_KIND_REFERENCE {
			fv.ReferenceMatched = matchReference(fd.Name, fv.Value)
		}
		result[fd.Name] = fv
	}

	return result
}

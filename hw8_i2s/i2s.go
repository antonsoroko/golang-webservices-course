package main

import (
	"fmt"
	"reflect"
)

func i2s(data interface{}, out interface{}) error {
	inValue := reflect.ValueOf(data)

	if reflect.ValueOf(out).Kind() != reflect.Ptr {
		err := fmt.Errorf("output data must be a pointer")
		fmt.Println("Error:", err)
		return err
	}

	outValue := reflect.ValueOf(out).Elem()

	if inValue.Kind() != outValue.Kind() {
		if !((inValue.Kind() == reflect.Float64 && outValue.Kind() == reflect.Int) ||
			(inValue.Kind() == reflect.Map && outValue.Kind() == reflect.Struct)) {
			err := fmt.Errorf("type mismatch: expected %v, got %v\n", outValue.Kind(), inValue.Kind())
			fmt.Println("Error:", err)
			return err
		}
	}

	fmt.Printf("in: type=%v, value=%#v \n", inValue.Kind(), inValue)
	switch outValue.Kind() {
	case reflect.String, reflect.Bool, reflect.Float32, reflect.Float64:
		outValue.Set(inValue)
	case reflect.Int:
		if inValue.Kind() == reflect.Float64 {
			outValue.SetInt(int64(inValue.Float()))
		} else {
			outValue.Set(inValue)
		}
	case reflect.Struct:
		if inValue.Kind() != reflect.Map {
			err := fmt.Errorf("input data must be map")
			fmt.Println("Error:", err)
			return err
		}

		outStruct := outValue
		fmt.Printf("\t%v have %d fields:\n", reflect.TypeOf(out), outStruct.NumField())
		for i := 0; i < outStruct.NumField(); i++ {
			fieldValue := outStruct.Field(i)
			fieldType := outStruct.Type().Field(i)
			fmt.Printf("\t\tStruct field: name=%v, type=%v, value=%v, tag=`%v`\n", fieldType.Name, fieldType.Type.Kind(), fieldValue, fieldType.Tag)

			mapKey := reflect.ValueOf(fieldType.Name)
			mapValue := inValue.MapIndex(mapKey)

			if mapValue.Kind() == reflect.Interface || mapValue.Kind() == reflect.Ptr { //PRT?
				mapValue = mapValue.Elem()
			}
			fmt.Printf("\t\tMap item: key=%v, value=%v, type=%v \n", mapKey, mapValue, mapValue.Kind())

			err := i2s(mapValue.Interface(), fieldValue.Addr().Interface())
			if err != nil {
				return err
			}
		}
	case reflect.Slice:
		if inValue.Kind() != reflect.Slice {
			err := fmt.Errorf("input data must be slice")
			fmt.Println("Error:", err)
			return err
		}

		outSlice := outValue
		fmt.Printf("\tout slice: type=%v \n", reflect.TypeOf(out).Elem())

		for i := 0; i < inValue.Len(); i++ {
			inSliceItem := inValue.Index(i)
			fmt.Printf("\tin slice: item=%v, type=%v \n", inSliceItem, inSliceItem.Elem().Kind())

			newElem := reflect.New(outSlice.Type().Elem()).Elem()
			outSlice.Set(reflect.Append(outSlice, newElem))
			outSliceItem := outSlice.Index(i)

			err := i2s(inSliceItem.Interface(), outSliceItem.Addr().Interface())
			if err != nil {
				return err
			}
		}
		/*for i, inSliceItem := range inValue.Seq2() {
			fmt.Printf("\tin slice: item=%v, type=%v \n", inSliceItem, inSliceItem.Kind())

			newElem := reflect.New(outSlice.Type().Elem()).Elem()
			outSlice.Set(reflect.Append(outSlice, newElem))
			outSliceItem := outSlice.Index(int(i.Int()))

			err := i2s(inSliceItem.Interface(), outSliceItem.Addr().Interface())
			if err != nil {
				return err
			}
		}*/
	default:
		fmt.Printf("\tunsupported type=%v \n", outValue.Kind())
	}

	fmt.Printf("out: type=%v, value=%#v \n", outValue.Kind(), outValue)

	return nil
}

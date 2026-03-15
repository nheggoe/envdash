package client

import (
	"context"
	"envdash/internal/model"
	"net/http"
	"reflect"
	"testing"
)

func TestCountriesClient_GetByCode(t *testing.T) {
	const url = "http://129.241.150.113:8080/v3.1"
	var base = NewBase(url, http.DefaultClient)
	type fields struct {
		Base Base
	}
	type args struct {
		ctx  context.Context
		code string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *model.Country
		wantErr bool
	}{
		{
			name:   "",
			fields: fields{base},
			args: args{
				ctx:  context.Background(),
				code: "no",
			},
			want: &model.Country{
				LatLng: []float64{62, 10},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &CountryClientImpl{
				Base: tt.fields.Base,
			}
			got, err := c.GetByCode(tt.args.ctx, tt.args.code)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetByCodeBatch() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetByCodeBatch() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewCountriesClient(t *testing.T) {
	type args struct {
		baseUrl string
		c       *http.Client
	}
	tests := []struct {
		name string
		args args
		want *CountryClientImpl
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewCountriesClient(tt.args.baseUrl, tt.args.c); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewCountriesClient() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCountriesClient_GetByCodeBatch(t *testing.T) {
	const url = "http://129.241.150.113:8080/v3.1"
	var base = NewBase(url, http.DefaultClient)
	type fields struct {
		Base Base
	}
	type args struct {
		ctx   context.Context
		codes []string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []*model.Country
		wantErr bool
	}{
		{
			name:   "no,se",
			fields: fields{base},
			args: args{
				ctx:   context.Background(),
				codes: []string{"no", "se"},
			},
			want: []*model.Country{
				&model.Country{
					LatLng: []float64{62, 10},
				},
				&model.Country{
					LatLng: []float64{62.0, 15.0},
				},
			},
			wantErr: false,
		},
		{
			name:   "invalid country name",
			fields: fields{base},
			args: args{
				ctx:   context.Background(),
				codes: []string{"nok", "eur"},
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &CountryClientImpl{
				Base: tt.fields.Base,
			}
			got, err := c.GetByCodeBatch(tt.args.ctx, tt.args.codes...)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetByCodeBatch() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetByCodeBatch() got = %v, want %v", got, tt.want)
			}
		})
	}
}

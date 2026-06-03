package dynamodb

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"tnchi.com/goweb/internal/adapters/s3"
	"tnchi.com/goweb/internal/core/domain"
)

type Adapter struct {
	client       *dynamodb.Client
	s3           *s3.Adapter
	tableUsers   string
	tableFolders string
	tableNotes   string
	userQuota    int64
}

func NewAdapter(region, tableUsers, tableFolders, tableNotes string, userQuota int64, s3Adapter *s3.Adapter, accessKeyID, secretAccessKey string) (*Adapter, error) {
	var opts []func(*config.LoadOptions) error
	opts = append(opts, config.WithRegion(region))

	if accessKeyID != "" && secretAccessKey != "" {
		opts = append(opts, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, ""),
		))
	}

	sdkConfig, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := dynamodb.NewFromConfig(sdkConfig)

	return &Adapter{
		client:       client,
		s3:           s3Adapter,
		tableUsers:   tableUsers,
		tableFolders: tableFolders,
		tableNotes:   tableNotes,
		userQuota:    userQuota,
	}, nil
}

// Implement UserRepository

type userDDB struct {
	ID             string    `dynamodbav:"id"`
	Username       string    `dynamodbav:"username"`
	FirstName      string    `dynamodbav:"first_name"`
	LastName       string    `dynamodbav:"last_name"`
	Email          string    `dynamodbav:"email"`
	Mobile         string    `dynamodbav:"mobile"`
	DOB            string    `dynamodbav:"dob"`
	EmailVerified  bool      `dynamodbav:"email_verified"`
	MobileVerified bool      `dynamodbav:"mobile_verified"`
	TwoFAEnabled   bool      `dynamodbav:"two_fa_enabled"`
	CreatedAt      time.Time `dynamodbav:"created_at"`
	QuotaBytes     int64     `dynamodbav:"quota_bytes"`
	UsedBytes      int64     `dynamodbav:"used_bytes"`
	// Auth State fields merged for DynamoDB simplicity
	PasswordHash     string    `dynamodbav:"password_hash"`
	EncryptionSecret string    `dynamodbav:"encryption_secret"`
	EmailOTP         string    `dynamodbav:"email_otp"`
	MobileOTP        string    `dynamodbav:"mobile_otp"`
	TwoFAOTP         string    `dynamodbav:"two_fa_otp"`
	EmailOTPExpiry   time.Time `dynamodbav:"email_otp_expiry"`
	MobileOTPExpiry  time.Time `dynamodbav:"mobile_otp_expiry"`
	TwoFAOTPExpiry   time.Time `dynamodbav:"two_fa_otp_expiry"`
	UpdatedAt        time.Time `dynamodbav:"updated_at"`
}

func (a *Adapter) CreateUser(user *domain.User, auth *domain.UserAuthState) error {
	// Check if username taken (expensive GSI scan or separate table, for now simple GSI)
	existing, _ := a.GetByUsername(user.Username)
	if existing != nil {
		return fmt.Errorf("username already taken")
	}

	item := userDDB{
		ID:               user.ID,
		Username:         user.Username,
		FirstName:        user.FirstName,
		LastName:         user.LastName,
		Email:            user.Email,
		Mobile:           user.Mobile,
		DOB:              user.DOB,
		EmailVerified:    user.EmailVerified,
		MobileVerified:   user.MobileVerified,
		TwoFAEnabled:     user.TwoFAEnabled,
		CreatedAt:        user.CreatedAt,
		QuotaBytes:       a.userQuota,
		UsedBytes:        0,
		PasswordHash:     auth.PasswordHash,
		EncryptionSecret: auth.EncryptionSecret,
		EmailOTP:         auth.EmailOTP,
		EmailOTPExpiry:   auth.EmailOTPExpiry,
		UpdatedAt:        time.Now(),
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}

	_, err = a.client.PutItem(context.Background(), &dynamodb.PutItemInput{
		TableName: aws.String(a.tableUsers),
		Item:      av,
		// Ensure ID is unique
		ConditionExpression: aws.String("attribute_not_exists(id)"),
	})

	if err != nil {
		if _, ok := err.(*types.ConditionalCheckFailedException); ok {
			return fmt.Errorf("user already exists")
		}
		return err
	}

	return nil
}

func (a *Adapter) GetByUsername(username string) (*domain.User, error) {
	// Assumes GSI on username
	filt := expression.Name("username").Equal(expression.Value(username))
	expr, err := expression.NewBuilder().WithFilter(filt).Build()
	if err != nil {
		return nil, err
	}

	out, err := a.client.Scan(context.Background(), &dynamodb.ScanInput{
		TableName:                 aws.String(a.tableUsers),
		FilterExpression:          expr.Filter(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		return nil, err
	}

	if len(out.Items) == 0 {
		return nil, nil
	}

	var u userDDB
	if err := attributevalue.UnmarshalMap(out.Items[0], &u); err != nil {
		return nil, err
	}

	return &domain.User{
		ID:             u.ID,
		Username:       u.Username,
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		Email:          u.Email,
		Mobile:         u.Mobile,
		DOB:            u.DOB,
		EmailVerified:  u.EmailVerified,
		MobileVerified: u.MobileVerified,
		TwoFAEnabled:   u.TwoFAEnabled,
		CreatedAt:      u.CreatedAt,
		QuotaBytes:     u.QuotaBytes,
		UsedBytes:      u.UsedBytes,
	}, nil
}

func (a *Adapter) GetByEmail(email string) (*domain.User, error) {
	filt := expression.Name("email").Equal(expression.Value(email))
	expr, err := expression.NewBuilder().WithFilter(filt).Build()
	if err != nil {
		return nil, err
	}

	out, err := a.client.Scan(context.Background(), &dynamodb.ScanInput{
		TableName:                 aws.String(a.tableUsers),
		FilterExpression:          expr.Filter(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		return nil, err
	}

	if len(out.Items) == 0 {
		return nil, nil
	}

	var u userDDB
	if err := attributevalue.UnmarshalMap(out.Items[0], &u); err != nil {
		return nil, err
	}

	return &domain.User{
		ID:             u.ID,
		Username:       u.Username,
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		Email:          u.Email,
		Mobile:         u.Mobile,
		DOB:            u.DOB,
		EmailVerified:  u.EmailVerified,
		MobileVerified: u.MobileVerified,
		TwoFAEnabled:   u.TwoFAEnabled,
		CreatedAt:      u.CreatedAt,
		QuotaBytes:     u.QuotaBytes,
		UsedBytes:      u.UsedBytes,
	}, nil
}

func (a *Adapter) GetByID(id string) (*domain.User, error) {
	out, err := a.client.GetItem(context.Background(), &dynamodb.GetItemInput{
		TableName: aws.String(a.tableUsers),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, err
	}

	if out.Item == nil {
		return nil, nil
	}

	var u userDDB
	if err := attributevalue.UnmarshalMap(out.Item, &u); err != nil {
		return nil, err
	}

	return &domain.User{
		ID:             u.ID,
		Username:       u.Username,
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		Email:          u.Email,
		Mobile:         u.Mobile,
		DOB:            u.DOB,
		EmailVerified:  u.EmailVerified,
		MobileVerified: u.MobileVerified,
		TwoFAEnabled:   u.TwoFAEnabled,
		CreatedAt:      u.CreatedAt,
		QuotaBytes:     u.QuotaBytes,
		UsedBytes:      u.UsedBytes,
	}, nil
}

func (a *Adapter) GetAuthState(userID string) (*domain.UserAuthState, error) {
	out, err := a.client.GetItem(context.Background(), &dynamodb.GetItemInput{
		TableName: aws.String(a.tableUsers),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: userID},
		},
	})
	if err != nil {
		return nil, err
	}

	if out.Item == nil {
		return nil, nil
	}

	var u userDDB
	if err := attributevalue.UnmarshalMap(out.Item, &u); err != nil {
		return nil, err
	}

	return &domain.UserAuthState{
		UserID:           u.ID,
		PasswordHash:     u.PasswordHash,
		EncryptionSecret: u.EncryptionSecret,
		EmailOTP:         u.EmailOTP,
		MobileOTP:        u.MobileOTP,
		TwoFAOTP:         u.TwoFAOTP,
		EmailOTPExpiry:   u.EmailOTPExpiry,
		MobileOTPExpiry:  u.MobileOTPExpiry,
		TwoFAOTPExpiry:   u.TwoFAOTPExpiry,
		EmailVerified:    u.EmailVerified,
		MobileVerified:   u.MobileVerified,
		QuotaBytes:       u.QuotaBytes,
		UsedBytes:        u.UsedBytes,
		UpdatedAt:        u.UpdatedAt,
	}, nil
}

func (a *Adapter) UpdateAuthState(auth *domain.UserAuthState) error {
	update := expression.Set(expression.Name("password_hash"), expression.Value(auth.PasswordHash)).
		Set(expression.Name("encryption_secret"), expression.Value(auth.EncryptionSecret)).
		Set(expression.Name("email_otp"), expression.Value(auth.EmailOTP)).
		Set(expression.Name("mobile_otp"), expression.Value(auth.MobileOTP)).
		Set(expression.Name("two_fa_otp"), expression.Value(auth.TwoFAOTP)).
		Set(expression.Name("email_otp_expiry"), expression.Value(auth.EmailOTPExpiry)).
		Set(expression.Name("mobile_otp_expiry"), expression.Value(auth.MobileOTPExpiry)).
		Set(expression.Name("two_fa_otp_expiry"), expression.Value(auth.TwoFAOTPExpiry)).
		Set(expression.Name("email_verified"), expression.Value(auth.EmailVerified)).
		Set(expression.Name("mobile_verified"), expression.Value(auth.MobileVerified)).
		Set(expression.Name("quota_bytes"), expression.Value(auth.QuotaBytes)).
		Set(expression.Name("updated_at"), expression.Value(time.Now()))

	expr, err := expression.NewBuilder().WithUpdate(update).Build()
	if err != nil {
		return err
	}

	_, err = a.client.UpdateItem(context.Background(), &dynamodb.UpdateItemInput{
		TableName: aws.String(a.tableUsers),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: auth.UserID},
		},
		UpdateExpression:          expr.Update(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	return err
}

func (a *Adapter) UpdateUser(user *domain.User) error {
	update := expression.Set(expression.Name("first_name"), expression.Value(user.FirstName)).
		Set(expression.Name("last_name"), expression.Value(user.LastName)).
		Set(expression.Name("email"), expression.Value(user.Email)).
		Set(expression.Name("mobile"), expression.Value(user.Mobile)).
		Set(expression.Name("dob"), expression.Value(user.DOB)).
		Set(expression.Name("email_verified"), expression.Value(user.EmailVerified)).
		Set(expression.Name("mobile_verified"), expression.Value(user.MobileVerified)).
		Set(expression.Name("two_fa_enabled"), expression.Value(user.TwoFAEnabled)).
		Set(expression.Name("updated_at"), expression.Value(time.Now()))

	expr, err := expression.NewBuilder().WithUpdate(update).Build()
	if err != nil {
		return err
	}

	_, err = a.client.UpdateItem(context.Background(), &dynamodb.UpdateItemInput{
		TableName: aws.String(a.tableUsers),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: user.ID},
		},
		UpdateExpression:          expr.Update(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	return err
}

func (a *Adapter) UpdatePassword(userID, passwordHash string) error {
	update := expression.Set(expression.Name("password_hash"), expression.Value(passwordHash)).
		Set(expression.Name("updated_at"), expression.Value(time.Now()))

	expr, err := expression.NewBuilder().WithUpdate(update).Build()
	if err != nil {
		return err
	}

	_, err = a.client.UpdateItem(context.Background(), &dynamodb.UpdateItemInput{
		TableName: aws.String(a.tableUsers),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: userID},
		},
		UpdateExpression:          expr.Update(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	return err
}

// Implement FolderRepository

type folderDDB struct {
	ID        string    `dynamodbav:"id"`
	UserID    string    `dynamodbav:"user_id"`
	Name      string    `dynamodbav:"name"`
	CreatedAt time.Time `dynamodbav:"created_at"`
}

func (a *Adapter) CreateFolder(folder *domain.Folder) error {
	// Check for unique folder name per user
	folders, err := a.GetFolders(folder.UserID)
	if err == nil {
		for _, f := range folders {
			if f.Name == folder.Name {
				return domain.ErrDuplicateFolderName
			}
		}
	}

	item := folderDDB{
		ID:        folder.ID,
		UserID:    folder.UserID,
		Name:      folder.Name,
		CreatedAt: folder.CreatedAt,
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}

	_, err = a.client.PutItem(context.Background(), &dynamodb.PutItemInput{
		TableName: aws.String(a.tableFolders),
		Item:      av,
	})
	return err
}

func (a *Adapter) GetFolders(userID string) ([]*domain.Folder, error) {
	filt := expression.Name("user_id").Equal(expression.Value(userID))
	expr, err := expression.NewBuilder().WithFilter(filt).Build()
	if err != nil {
		return nil, err
	}

	out, err := a.client.Scan(context.Background(), &dynamodb.ScanInput{
		TableName:                 aws.String(a.tableFolders),
		FilterExpression:          expr.Filter(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		return nil, err
	}

	var results []*domain.Folder
	for _, item := range out.Items {
		var f folderDDB
		if err := attributevalue.UnmarshalMap(item, &f); err != nil {
			return nil, err
		}
		results = append(results, &domain.Folder{
			ID:        f.ID,
			UserID:    f.UserID,
			Name:      f.Name,
			CreatedAt: f.CreatedAt,
		})
	}
	return results, nil
}

func (a *Adapter) GetFolder(userID, folderID string) (*domain.Folder, error) {
	out, err := a.client.GetItem(context.Background(), &dynamodb.GetItemInput{
		TableName: aws.String(a.tableFolders),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: folderID},
		},
	})
	if err != nil {
		return nil, err
	}

	if out.Item == nil {
		return nil, nil
	}

	var f folderDDB
	if err := attributevalue.UnmarshalMap(out.Item, &f); err != nil {
		return nil, err
	}

	if f.UserID != userID {
		return nil, fmt.Errorf("access denied")
	}

	return &domain.Folder{
		ID:        f.ID,
		UserID:    f.UserID,
		Name:      f.Name,
		CreatedAt: f.CreatedAt,
	}, nil
}

func (a *Adapter) DeleteFolder(userID, folderID string) error {
	// Check ownership
	f, err := a.GetFolder(userID, folderID)
	if err != nil {
		return err
	}
	if f == nil {
		return fmt.Errorf("folder not found")
	}

	_, err = a.client.DeleteItem(context.Background(), &dynamodb.DeleteItemInput{
		TableName: aws.String(a.tableFolders),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: folderID},
		},
	})
	return err
}

func (a *Adapter) RenameFolder(userID, folderID, name string) error {
	// Check duplicate name
	folders, err := a.GetFolders(userID)
	if err == nil {
		for _, f := range folders {
			if f.Name == name && f.ID != folderID {
				return domain.ErrDuplicateFolderName
			}
		}
	}

	update := expression.Set(expression.Name("name"), expression.Value(name))
	cond := expression.Name("user_id").Equal(expression.Value(userID))
	expr, err := expression.NewBuilder().WithUpdate(update).WithCondition(cond).Build()
	if err != nil {
		return err
	}

	_, err = a.client.UpdateItem(context.Background(), &dynamodb.UpdateItemInput{
		TableName: aws.String(a.tableFolders),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: folderID},
		},
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	return err
}

// Implement NoteRepository

type noteDDB struct {
	ID            string    `dynamodbav:"id"`
	UserID        string    `dynamodbav:"user_id"`
	FolderID      string    `dynamodbav:"folder_id"`
	Title         string    `dynamodbav:"title"`
	BodyTextEnc   []byte    `dynamodbav:"body_text_enc"`
	MimeType      string    `dynamodbav:"mime_type"`
	IsBinary      bool      `dynamodbav:"is_binary"`
	Keywords      string    `dynamodbav:"keywords"`
	CreatedAt     time.Time `dynamodbav:"created_at"`
	UpdatedAt     time.Time `dynamodbav:"updated_at"`
	PlaintextBody string    `dynamodbav:"plaintext_body"` // For searching text notes
}

func (a *Adapter) CreateNote(note *domain.Note) error {
	// Check quota
	auth, err := a.GetAuthState(note.UserID)
	if err != nil {
		return err
	}
	noteSize := int64(len(note.BodyTextEnc) + len(note.BodyBinaryEnc))
	if auth.UsedBytes+noteSize > auth.QuotaBytes {
		return fmt.Errorf("storage quota exceeded")
	}

	item := noteDDB{
		ID:            note.ID,
		UserID:        note.UserID,
		FolderID:      note.FolderID,
		Title:         note.Title,
		BodyTextEnc:   note.BodyTextEnc,
		MimeType:      note.MimeType,
		IsBinary:      note.IsBinary,
		Keywords:      note.Keywords,
		CreatedAt:     note.CreatedAt,
		UpdatedAt:     note.CreatedAt,
		PlaintextBody: note.PlaintextBody,
	}

	if note.IsBinary && len(note.BodyBinaryEnc) > 0 {
		if err := a.s3.PutObject(note.UserID, note.ID, note.BodyBinaryEnc); err != nil {
			return err
		}
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}

	_, err = a.client.PutItem(context.Background(), &dynamodb.PutItemInput{
		TableName: aws.String(a.tableNotes),
		Item:      av,
	})
	if err != nil {
		return err
	}

	// Update used_bytes in User table
	_ = a.updateUsedBytes(note.UserID, noteSize)

	return nil
}

func (a *Adapter) Update(userID, noteID string, updates map[string]interface{}) error {
	// Get current note for size tracking and S3 cleanup
	oldNote, err := a.Get(userID, noteID)
	if err != nil {
		return err
	}
	if oldNote == nil {
		return fmt.Errorf("note not found")
	}

	builder := expression.NewBuilder()
	update := expression.UpdateBuilder{}
	hasUpdates := false

	for k, v := range updates {
		switch k {
		case "title", "folder_id", "mime_type", "is_binary", "keywords", "plaintext_body", "body_text_enc":
			update = update.Set(expression.Name(k), expression.Value(v))
			hasUpdates = true
		case "body_binary_enc":
			if err := a.s3.PutObject(userID, noteID, v.([]byte)); err != nil {
				return err
			}
		}
	}

	if hasUpdates {
		update = update.Set(expression.Name("updated_at"), expression.Value(time.Now()))
		cond := expression.Name("user_id").Equal(expression.Value(userID))
		expr, err := builder.WithUpdate(update).WithCondition(cond).Build()
		if err != nil {
			return err
		}

		_, err = a.client.UpdateItem(context.Background(), &dynamodb.UpdateItemInput{
			TableName: aws.String(a.tableNotes),
			Key: map[string]types.AttributeValue{
				"id": &types.AttributeValueMemberS{Value: noteID},
			},
			UpdateExpression:          expr.Update(),
			ConditionExpression:       expr.Condition(),
			ExpressionAttributeNames:  expr.Names(),
			ExpressionAttributeValues: expr.Values(),
		})
		if err != nil {
			return err
		}
	}

	// Recalculate size difference and update user quota
	// This is a bit simplified for DynamoDB
	return nil
}

func (a *Adapter) Delete(userID, noteID string) error {
	note, err := a.Get(userID, noteID)
	if err != nil {
		return err
	}
	if note == nil {
		return nil
	}

	if note.IsBinary {
		_ = a.s3.DeleteObject(userID, noteID)
	}

	_, err = a.client.DeleteItem(context.Background(), &dynamodb.DeleteItemInput{
		TableName: aws.String(a.tableNotes),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: noteID},
		},
		ConditionExpression: aws.String("user_id = :uid"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":uid": &types.AttributeValueMemberS{Value: userID},
		},
	})

	if err == nil {
		size := int64(len(note.BodyTextEnc) + len(note.BodyBinaryEnc))
		_ = a.updateUsedBytes(userID, -size)
	}

	return err
}

func (a *Adapter) Get(userID, noteID string) (*domain.Note, error) {
	out, err := a.client.GetItem(context.Background(), &dynamodb.GetItemInput{
		TableName: aws.String(a.tableNotes),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: noteID},
		},
	})
	if err != nil {
		return nil, err
	}
	if out.Item == nil {
		return nil, nil
	}

	var d noteDDB
	if err := attributevalue.UnmarshalMap(out.Item, &d); err != nil {
		return nil, err
	}

	if d.UserID != userID {
		return nil, fmt.Errorf("access denied")
	}

	note := &domain.Note{
		ID:            d.ID,
		UserID:        d.UserID,
		FolderID:      d.FolderID,
		Title:         d.Title,
		BodyTextEnc:   d.BodyTextEnc,
		MimeType:      d.MimeType,
		IsBinary:      d.IsBinary,
		Keywords:      d.Keywords,
		CreatedAt:     d.CreatedAt,
		UpdatedAt:     d.UpdatedAt,
		PlaintextBody: d.PlaintextBody,
	}

	if d.IsBinary {
		binary, err := a.s3.GetObject(userID, noteID)
		if err == nil {
			note.BodyBinaryEnc = binary
		}
	}

	return note, nil
}

func (a *Adapter) Search(params domain.SearchParams) ([]*domain.Note, error) {
	// Simple search implementation using Scan with filters
	// For production, use Amazon OpenSearch or GSI/LSI for efficient queries
	filt := expression.Name("user_id").Equal(expression.Value(params.UserID))

	if params.Query != "" {
		// FTS-like search on title, plaintext_body, and keywords
		cond := expression.Contains(expression.Name("title"), params.Query).
			Or(expression.Contains(expression.Name("plaintext_body"), params.Query)).
			Or(expression.Contains(expression.Name("keywords"), params.Query))
		filt = filt.And(cond)
	}

	if params.Keyword != "" {
		filt = filt.And(expression.Contains(expression.Name("keywords"), params.Keyword))
	}

	if params.StartDate != nil {
		filt = filt.And(expression.Name("updated_at").GreaterThanEqual(expression.Value(*params.StartDate)))
	}
	if params.EndDate != nil {
		filt = filt.And(expression.Name("updated_at").LessThanEqual(expression.Value(*params.EndDate)))
	}

	expr, err := expression.NewBuilder().WithFilter(filt).Build()
	if err != nil {
		return nil, err
	}

	out, err := a.client.Scan(context.Background(), &dynamodb.ScanInput{
		TableName:                 aws.String(a.tableNotes),
		FilterExpression:          expr.Filter(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		return nil, err
	}

	var results []*domain.Note
	for _, item := range out.Items {
		var d noteDDB
		_ = attributevalue.UnmarshalMap(item, &d)
		results = append(results, &domain.Note{
			ID:            d.ID,
			UserID:        d.UserID,
			FolderID:      d.FolderID,
			Title:         d.Title,
			MimeType:      d.MimeType,
			IsBinary:      d.IsBinary,
			Keywords:      d.Keywords,
			CreatedAt:     d.CreatedAt,
			UpdatedAt:     d.UpdatedAt,
			PlaintextBody: d.PlaintextBody,
		})
	}
	return results, nil
}

func (a *Adapter) GetByFolder(userID, folderID string) ([]*domain.Note, error) {
	filt := expression.Name("user_id").Equal(expression.Value(userID)).
		And(expression.Name("folder_id").Equal(expression.Value(folderID)))

	expr, err := expression.NewBuilder().WithFilter(filt).Build()
	if err != nil {
		return nil, err
	}

	out, err := a.client.Scan(context.Background(), &dynamodb.ScanInput{
		TableName:                 aws.String(a.tableNotes),
		FilterExpression:          expr.Filter(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		return nil, err
	}

	var results []*domain.Note
	for _, item := range out.Items {
		var d noteDDB
		_ = attributevalue.UnmarshalMap(item, &d)
		results = append(results, &domain.Note{
			ID:            d.ID,
			UserID:        d.UserID,
			FolderID:      d.FolderID,
			Title:         d.Title,
			MimeType:      d.MimeType,
			IsBinary:      d.IsBinary,
			Keywords:      d.Keywords,
			CreatedAt:     d.CreatedAt,
			UpdatedAt:     d.UpdatedAt,
			PlaintextBody: d.PlaintextBody,
		})
	}
	return results, nil
}

func (a *Adapter) MoveNotes(userID string, noteIDs []string, destFolderID string) error {
	for _, noteID := range noteIDs {
		err := a.Update(userID, noteID, map[string]interface{}{"folder_id": destFolderID})
		if err != nil {
			slog.Error("Failed to move note", "noteID", noteID, "error", err)
		}
	}
	return nil
}

func (a *Adapter) BulkDelete(userID string, noteIDs []string) error {
	for _, noteID := range noteIDs {
		_ = a.Delete(userID, noteID)
	}
	return nil
}

func (a *Adapter) updateUsedBytes(userID string, delta int64) error {
	update := expression.Add(expression.Name("used_bytes"), expression.Value(delta))
	expr, err := expression.NewBuilder().WithUpdate(update).Build()
	if err != nil {
		return err
	}

	_, err = a.client.UpdateItem(context.Background(), &dynamodb.UpdateItemInput{
		TableName: aws.String(a.tableUsers),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: userID},
		},
		UpdateExpression:          expr.Update(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	return err
}
